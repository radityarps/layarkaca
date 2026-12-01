# HTTP contract and Postman testing

Only GET /health exists today. The rest are planned v1 contracts. The public schedule is also the movie browser; grouped management actions such as seeding the admin, migrations and internal refund retries are not public HTTP endpoints.

Import the [Postman v2.1 collection](../postman/layarkaca.postman_collection.json). Select a private local environment. Use baseUrl http://localhost:8080 (the host-published API, not the Compose service name). Set credentials and simulatorToken locally; never export populated environments or share live tokens. Login returns an opaque bearer token; registration and create requests return an id. Scripts save these in the selected environment. Customer and admin tokens are separate. Simulator-only callbacks require a separate configured credential and must not accept customer or admin tokens.

## Trying a flow

After the relevant milestones land, start the seeded Compose stack. Set date and startsAt to a future cinema day and instant (at least 24 hours ahead to test customer cancellation). Use seeded auditoriumId and the cinema currency. Register a customer, log in, browse the schedule and seat map, copy showtimeId and seatId, hold the seat, and start payment. For a simulator success set amountMinor in the request body to the actual quote. Re-send the same event ID to test duplicate delivery; use a fresh ID for each new event. For failure use outcome failed. After eligible cancellation inspect the reservation for its refundId before delivering a refund result. Use the staff token for administrative operations. Verify the booking and report after each event.

Requests are independent examples, not a collection-runner sequence: promotion, logout, deletion and cancellation change subsequent preconditions. Use disposable test data for destructive examples. Each request checks its expected success status. For negative tests, check missing/invalid credentials (401), insufficient role (403), bad dates (400), or conflicting seats (409) instead. The milestone specs define the database-backed and race tests.

## Inventory

| Group | Method | Path and example filters | Success |
| --- | --- | --- | --- |
| Public | GET | `/health` | 200 |
| Public | GET | `/showtimes?date={date}` | 200 |
| Public | GET | `/showtimes/{showtimeId}/seats` | 200 |
| Accounts | POST | `/users` | 201 |
| Accounts | POST | `/sessions` | 200 |
| Accounts | DELETE | `/sessions/current` | 204 |
| Staff | PUT | `/admin/users/{customerId}/role` | 204 |
| Staff | POST | `/admin/movies` | 201 |
| Staff | PUT | `/admin/movies/{movieId}` | 200 |
| Staff | DELETE | `/admin/movies/{movieId}` | 204 |
| Staff | POST | `/admin/showtimes` | 201 |
| Staff | PUT | `/admin/showtimes/{showtimeId}` | 200 |
| Staff | DELETE | `/admin/showtimes/{showtimeId}` | 204 |
| Reservations | POST | `/reservations` | 201 |
| Reservations | GET | `/reservations` | 200 |
| Reservations | GET | `/reservations/{reservationId}` | 200 |
| Payments | POST | `/reservations/{reservationId}/payments` | 201 |
| Payments | POST | `/simulator/payment-events` | 204 |
| Reservations | POST | `/reservations/{reservationId}/cancellation` | 204 |
| Staff | POST | `/admin/showtimes/{showtimeId}/cancellation` | 204 |
| Payments | POST | `/simulator/refund-events` | 204 |
| Reporting | GET | `/admin/reservations?showtimeId={showtimeId}&customerId={customerId}&status={status}` | 200 |
| Reporting | GET | `/admin/reports/screenings?date={date}` | 200 |
| Reporting | GET | `/admin/reports/screenings?showtimeId={showtimeId}` | 200 |
