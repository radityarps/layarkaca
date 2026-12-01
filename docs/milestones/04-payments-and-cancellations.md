# Milestone 4: Confirm payments, cancel and refund

## Outcome

A simulated payment buys every held seat or none. A late payment never displaces another customer. Builds on [seat holds](03-seat-holds.md); no real payment gateway or card data.

## Transition contract

| Event | Result |
| --- | --- |
| Matching successful payment, hold still owned and valid, show on sale | Record collection and confirm the reservation once. |
| Payment failure on pending hold | Mark failed and release its seats. A later attempt needs a fresh hold. |
| Success after expiry, failure or screening cancellation | Record actual collection and full refund owed; no ticket and no change to any replacement booking. |
| Duplicate notification for the same payment | No additional collection, confirmation or refund. Failure after confirmation cannot undo a paid booking. A genuinely distinct extra charge is not a duplicate: refund it without issuing extra seats. |
| Amount or currency differs from quote | Never confirm. Record the discrepancy and, if collected, refund the actual charge in its original currency. |
| Refund completion | Record the money returned once; until then show it as owed. A failed refund remains owed and can be retried without double payment. |

Only the simulator can report settlement, not a customer asserting that they paid. Associate provider payment and event IDs with a known reservation. Unknown references must not mutate reservations. Compare deadline against authoritative transaction time when confirming, not a client timestamp. Commit the booking change and its financial record together; do not hold database locks while awaiting a provider.

## Cancellation contract

- Customer cancellation applies to the entire confirmed reservation. Allow it only for its owner and only when `now <= start - 24 hours` (elapsed hours, not the preceding calendar day). Atomically cancel, release the seats, and record the full refund obligation. A blocked cancellation changes nothing.
- An admin may cancel a future screening even inside the customer cutoff. Close sales, release pending holds, cancel confirmed reservations, and record refunds for collected payments. Keep the screening and booking history. Repeating cancellation must not duplicate obligations.

## Acceptance checks

1. A Friday 19:00 screening can be cancelled by its customer at Thursday 19:00 exactly. At 19:00:01 reject it. Test with controlled time and fresh reservations in each case.
2. Deliver success twice for one two-seat payment. Expect two confirmed seats, one collection. Cancel and retry refund completion twice: expect one refund, not two.
3. Give A1 to a new owner after expiry; deliver the old success. The old customer is owed a refund and the new owner retains A1.
4. Race admin cancellation with payment success. In either ordering there is no confirmed ticket on the cancelled show; every collected payment is refunded or recorded as owed. No new hold succeeds after cancellation commits.
5. Simulate a refund failure and retry. Customer history distinguishes cancelled admission from a completed refund; no failed refund restores seats to the old owner.
