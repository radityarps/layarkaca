# PostgreSQL arbitrates seat ownership

Use handwritten SQL, not an ORM, and one inventory row per `(showtime_id, seat_id)` with a unique key. A Go mutex cannot protect seats across processes, and holding a transaction open during checkout would tie database resources to a ten-minute user action.

For a hold, lock all requested inventory rows in stable seat order in one short transaction, check availability against database time after locking, and assign every seat or none. Persist the hold deadline and quoted amount before commit. An expired claim must be reclaimable without waiting for a cleanup job. Confirmation and release must verify current ownership; an old payment or timer cannot take or free a newer customer's seat. Serialize showtime cancellation against these changes and record each provider result and refund obligation idempotently. Test contention with separate database connections, not a mock repository.
