# item flow

Generated from `app/flows` by `go test ./flows -run TestWriteDiagrams`.
FloCafe oracle: `docs/state-machines/flocafe-transitions.md`.

```mermaid
stateDiagram-v2
    [*] --> pending
    note right of completed : legacy read-only state (no writer)
    cancelled --> pending: restore
    cancelled --> served: restore
    completed --> cancelled: cancel
    completed --> cancelled: cancel_all
    completed --> refunded: refund
    pending --> void_adjustment: adjust
    pending --> cancelled: cancel
    pending --> cancelled: cancel_all
    pending --> ready: mark_ready
    pending --> pending: reset_pending
    pending --> served: serve
    pending --> served: serve_all
    pending --> preparing: start_preparing
    preparing --> cancelled: cancel_all
    preparing --> ready: mark_ready
    preparing --> refunded: refund
    preparing --> pending: reset_pending
    preparing --> served: serve
    preparing --> served: serve_all
    preparing --> preparing: start_preparing
    preparing --> voided: void
    ready --> cancelled: cancel_all
    ready --> ready: mark_ready
    ready --> refunded: refund
    ready --> pending: reset_pending
    ready --> served: serve
    ready --> served: serve_all
    ready --> preparing: start_preparing
    ready --> voided: void
    served --> cancelled: cancel
    served --> cancelled: cancel_all
    served --> ready: mark_ready
    served --> refunded: refund
    served --> pending: reset_pending
    served --> served: serve
    served --> preparing: start_preparing
    served --> voided: void
```

Legacy state `completed`: legacy read-only state (no writer).

## Odd edges

- `item` preparing -> pending (`reset_pending`): FloCafe main/routes/order-items.ts:328-333
- `item` ready -> pending (`reset_pending`): FloCafe main/routes/order-items.ts:328-333
- `item` served -> pending (`reset_pending`): FloCafe main/routes/order-items.ts:328-333
- `item` ready -> preparing (`start_preparing`): FloCafe main/routes/kds.ts:652-657
- `item` served -> preparing (`start_preparing`): FloCafe main/routes/kds.ts:652-657
- `item` pending -> ready (`mark_ready`): FloCafe main/services/kds.ts:687-692
- `item` served -> ready (`mark_ready`): FloCafe main/kds-server.ts:974-983
- `item` pending -> served (`serve`): FloCafe main/routes/kds.ts:652-657
- `item` preparing -> served (`serve`): FloCafe main/routes/kds.ts:652-657
- `item` pending -> cancelled (`cancel_all`): FloCafe main/routes/orders.ts:4178-4180
- `item` preparing -> cancelled (`cancel_all`): FloCafe main/routes/orders.ts:4178-4180
- `item` ready -> cancelled (`cancel_all`): FloCafe main/routes/orders.ts:4178-4180
- `item` served -> cancelled (`cancel_all`): FloCafe main/routes/orders.ts:4178-4180
- `item` completed -> cancelled (`cancel`): FloCafe main/routes/orders.ts:6478-6480,1422
- `item` completed -> cancelled (`cancel_all`): FloCafe main/routes/orders.ts:4178-4180
- `item` pending -> served (`serve_all`): FloCafe main/routes/orders.ts:4117-4120
- `item` preparing -> served (`serve_all`): FloCafe main/routes/orders.ts:4117-4120
- `item` ready -> served (`serve_all`): FloCafe main/routes/orders.ts:4117-4120
- `item` cancelled -> pending (`restore`): FloCafe main/routes/orders.ts:7468
- `item` cancelled -> served (`restore`): FloCafe main/routes/orders.ts:7468
- `item` pending -> void_adjustment (`adjust`): FloCafe main/routes/orders.ts:6595
