# Milestone 3: Select and hold seats under contention

## Outcome

Guests can see a showtime's numbered seats. A customer can claim a group while paying, without partially booking it or blocking a database connection for ten minutes. Requires the accounts, showtimes and authorization in [milestone 2](02-manage-catalog.md).

## Contract

- Public seat map: identify the auditorium, seats, availability and quoted category price/currency. Never expose the holder's identity. Two screenings in one auditorium have independent inventory. A displayed seat is not a promise until the hold commits.
- Signed-in customer requests one or more distinct seats in one active future showtime. Reject empty, repeated, unknown or wrong-room seats. A conflict on any seat rejects the entire request, with no payment started. The authenticated user is the owner; do not accept an owner supplied by the client.
- Success returns a reservation reference, pending-payment state, selected seats, captured unit price, total, currency, expiration instant and whether a confirmed purchase would still be cancellable. All seats have the show's auditorium-category price. Category price changes must not alter this hold's total.
- Deadline is the earlier of creation plus ten minutes and showtime start. At equality the hold is expired. Reclaim without waiting for a cleanup task. On release, only release seats still owned by that reservation. Persist historical lines even after seats are released.
- Customers can list their own reservations and inspect their current status, including expired and cancelled ones. Deny access to another customer's reservation without leaking seat or payment details.

## Acceptance checks

1. Against PostgreSQL from independent connections, request A1+A2 and A2+A3 concurrently. One whole set wins; the other request gets a conflict and its unshared seat remains free. A1 for a different screening stays unaffected.
2. A hold created at 18:55 for a 19:00 show expires at 19:00, not 19:05. A hold expiring earlier than the show permits resale at the exact deadline, but sales never reopen after showtime starts.
3. Rebook an expired seat, then deliver the old release again: the replacement owner's hold remains intact. Check both the seat map and each owner's reservation history.
4. Attempt to buy inside the 24-hour cancellation window: the hold is allowed and the no-cancellation warning is visible before payment.

Use the [seat ownership ADR](../adr/0002-seat-ownership.md). The payment outcome that converts a hold to tickets is specified in [milestone 4](04-payments-and-cancellations.md).
