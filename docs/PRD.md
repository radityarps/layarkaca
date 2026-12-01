# Layarkaca · Movie Reservation System v1

## Goal and scope

Let a customer find a screening, pay for specific seats, and manage the reservation. Let cinema staff schedule movies without room conflicts and reconcile seats sold with money collected. For the builder, success means explaining and testing the SQL, transaction boundaries, and authorization rules behind those outcomes.

One cinema, multiple auditoriums, fixed numbered seats, one price per showtime derived from the auditorium category. Backend only: one Go application and PostgreSQL with handwritten SQL. No real card data, payment gateway, frontend, seat-tier pricing, or multi-cinema support in v1.

## Delivery and verification

Docker Compose is the required development and integration-test environment for every milestone; see the [runtime decision](adr/0003-docker-compose.md). Each slice must be demonstrable against the containerized API. Every added or changed endpoint ships with a matching request and expected response status in the [Postman contract](http-api.md). Collection checks complement, not replace, automated database and concurrency tests.

## Users and access

| Actor | Allowed actions |
| --- | --- |
| Guest | Register, log in, browse movies and showtimes by date, view available seats. Availability is a snapshot, not a guarantee. |
| Customer | Place holds, pay through the simulator, view their own reservation history and cancel eligible reservations. |
| Admin | Manage movies and showtimes, cancel screenings, promote users, view all reservations and reports. |

New accounts are customers regardless of submitted role. Bootstrap the first admin from a seed with credentials supplied outside source control. Enforce roles and ownership on the server, store only password hashes, and use expiring authenticated sessions. A customer guessing another reservation ID must not be able to read or change it.

## Catalog and scheduling

- Admins create, update and delete movies with title, description, poster image reference, runtime and genres. A movie may have multiple genres and showtimes. Archive instead of destroying linked history; resolve upcoming screenings explicitly before removing a movie from sale.
- Each showtime belongs to one movie and one auditorium. Store start and end instants; default the end from movie runtime when scheduling. Later runtime edits do not move existing shows.
- Reject overlapping active screenings in the same auditorium, including simultaneous admin writes. Back-to-back screenings are allowed; different rooms may screen at the same time.
- Browse by the local calendar date on which a screening **starts**, not by UTC date. Configure one cinema timezone and currency before seeding the catalog.
- Edit or delete unbooked future shows. If a show has live holds or confirmed seats, cancel it rather than silently moving customers. Admin cancellation closes sales, releases holds and refunds every confirmed booking in full, even inside the customer cutoff. Retain the cancellation history.

## Reservation and payment rules

1. An authenticated customer requests distinct seats from one future, active showtime. Reject empty selections and seats outside that room. Grant all seats together or none. Capture the auditorium category's price per seat at hold creation; subsequent price changes do not alter the quote.
2. The hold expires at the earlier of ten minutes after creation or showtime start. Until then, other customers cannot claim those seats. At the deadline the hold is no longer valid. Payment failure releases the whole hold.
3. The simulator can deliver success, failure, duplicate and delayed results. A timely success confirms only a still-valid hold for the quoted amount. A late successful charge on an expired or cancelled hold creates a full refund obligation, never a ticket. Duplicate results must not double-confirm, charge or refund. Track pending refunds until completed.
4. Only the owner may cancel a confirmed reservation, in full, when **start time minus current time is at least 24 hours**. Cancellation releases every seat and triggers a full refund. A purchase inside the window is allowed but is immediately non-cancellable; expose that fact before payment. The admin screening-cancellation rule is separate.

## Data and reporting

Users own reservations. Each reservation references one showtime, its selected seats and their quoted prices. An auditorium belongs to a category and owns its physical seats; each screening has its own sellable inventory. Preserve historical reservation lines separately from current seat ownership so resale never rewrites a previous customer's history. Associate payment results and refunds with the original reservation.

Admins can list reservations by showtime, customer and status, and aggregate by showtime or cinema-local screening date. Report physical capacity, active held seats, confirmed seats and available seats. For an on-sale show these three seat counts must sum to capacity. Cancelled shows are not on sale, even where no seats remain claimed. Report collected payments, completed refunds, net revenue (collected minus completed refunds), and refunds still owed separately. Attribute each amount to its screening, including later refunds. Use integer minor currency units; do not multiply payment amounts by joining one payment to multiple seat rows.

## Acceptance examples

| Scenario | Expected result |
| --- | --- |
| Two concurrent requests select A1+A2 and A2+A3. | Exactly one full hold succeeds; the losing request claims neither seat. |
| An expired hold's customer pays after A1 has been rebooked. | New owner unaffected; exactly one refund owed for the late charge, including on duplicate notification. |
| Friday 19:00 start; owner cancels Thursday 19:00 or Thursday 19:00:01. | At 19:00 accept and refund; one second later reject without changing the reservation. |
| Admin cancels a show with pending and confirmed bookings. | No more sales, all holds released, confirmed bookings cancelled, one full refund per collected payment. |
| Four-seat room, two seats sold at 100 units each, then both cancelled and refund completed. | Before cancellation: two confirmed, two available, net 200. After refund: four available, net zero, original reservation still visible. |

## Learning milestones (implementation order)

1. [Browse a seeded schedule](milestones/01-browse-showtimes.md): schema migrations, keys, joins, date boundaries; return showtimes for a date from PostgreSQL.
2. [Protect writes](milestones/02-manage-catalog.md): registration, login, admin seed and promotion; test role and ownership denials. Add catalog management and database-enforced room scheduling.
3. [Reserve under contention](milestones/03-seat-holds.md): transactions, row locking, expiry and all-or-nothing holds. Drive simultaneous requests from Go against independent PostgreSQL connections.
4. [Settle and reverse payments](milestones/04-payments-and-cancellations.md): simulator, duplicate results, expiry races, customer cutoff and admin cancellation. Test with a controlled clock rather than waiting ten minutes.
5. [Reconcile reports](milestones/05-reservation-reporting.md): compare SQL aggregates with known reservation and payment histories, including resale and late refunds. Inspect query plans before adding indexes for speed.

Working assumptions for these milestones: poster URLs rather than uploads, seeded rooms and categories rather than an auditorium editor, no cleaning buffer beyond scheduled end time. Revisit these if actual cinema operations require them.
