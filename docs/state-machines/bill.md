# bill flow

Generated from `app/flows` by `go test ./flows -run TestWriteDiagrams`.
FloCafe oracle: `docs/state-machines/flocafe-transitions.md`.

```mermaid
stateDiagram-v2
    [*] --> unpaid
    note right of partially_paid : legacy alias of partial (no writer)
    paid --> unpaid: recalc
    paid --> partially_refunded: refund
    paid --> refunded: refund
    partial --> partial: pay
    partial --> paid: pay
    partial --> paid: recalc
    partial --> partially_refunded: refund
    partial --> refunded: refund
    partial --> paid: settle
    partially_paid --> partial: pay
    partially_paid --> paid: pay
    partially_paid --> paid: recalc
    partially_paid --> partially_refunded: refund
    partially_paid --> refunded: refund
    partially_paid --> paid: settle
    partially_refunded --> partially_refunded: refund
    partially_refunded --> refunded: refund
    unpaid --> partial: pay
    unpaid --> paid: pay
    unpaid --> paid: recalc
    unpaid --> paid: settle
```

Legacy state `partially_paid`: legacy alias of partial (no writer).

## Odd edges

- `bill` paid -> unpaid (`recalc`): FloCafe main/routes/bills.ts:2065-2070
