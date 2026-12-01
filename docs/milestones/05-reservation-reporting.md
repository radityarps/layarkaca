# Milestone 5: Reconcile reservations, capacity and revenue

## Outcome

An admin can answer: who booked a screening, how many seats are still available, and how much money has actually been retained? Use the reservation history and payment outcomes from [milestone 4](04-payments-and-cancellations.md), not current ticket price multiplied by seats sold.

## Report contract

- Admin-only reservation listing supports filters for showtime, customer and state. Include reservation reference, seat labels, status, quoted amount/currency and refund status. Apply filters together. Customers use their own history, never this cross-customer endpoint.
- Report for one showtime or a cinema-local screening date. The date uses the same start-time boundary as [public browsing](01-browse-showtimes.md), but includes cancelled shows. Attribute later refunds to the original screening rather than the refund processing date. This is a screening report, not a daily cash ledger.
- Capacity is scheduled physical seats per screening (one four-seat room screened twice contributes eight). Report currently held, confirmed and available seats. Expired or released claims do not count as held. For a future on-sale show, held + confirmed + available = capacity. Closed screenings have zero available for sale; expose closed status rather than implying every unclaimed seat is available.
- Financial fields: collected, completed refunds, net = collected minus completed refunds, and outstanding refunds. Amounts are integer minor units, grouped by currency; do not sum unlike currencies. Pending or failed payments contribute no collected revenue. Aggregate payments independently of reservation lines so a multi-seat booking does not multiply its charge.

## Acceptance ledger

Use one future four-seat show, tickets at 100 minor units, and no other payments:

| Snapshot | Held / confirmed / available | Collected / refunded / net / owed |
| --- | --- | --- |
| Customer holds two seats | 2 / 0 / 2 | 0 / 0 / 0 / 0 |
| One payment succeeds | 0 / 2 / 2 | 200 / 0 / 200 / 0 |
| Eligible customer cancels; refund pending | 0 / 0 / 4 | 200 / 0 / 200 / 200 |
| Refund completes | 0 / 0 / 4 | 200 / 200 / 0 / 0 |
| Another customer buys one released seat | 0 / 1 / 3 | 300 / 200 / 100 / 0 |

Also verify that a show with no bookings still appears with zero revenue; a cancelled show cannot advertise available seats; equivalent showtime and single-show date reports agree; anonymous requests and customer accounts cannot retrieve the report. Run these checks on PostgreSQL with real joins and aggregates. Data exports, forecasting and accounting integrations are out of scope.
