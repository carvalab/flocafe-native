# order flow

Generated from `app/flows` by `go test ./flows -run TestWriteDiagrams`.
FloCafe oracle: `docs/state-machines/flocafe-transitions.md`.

```mermaid
stateDiagram-v2
    [*] --> pending
    pending --> cancelled: cancel
    pending --> cancelled: cancel_empty
    pending --> completed: complete
    pending --> completed: complete_settled
    pending --> preparing: prepare
    pending --> ready: ready
    pending --> preparing: reconcile_preparing
    pending --> ready: reconcile_ready
    pending --> served: reconcile_served
    pending --> served: serve
    pending --> completed: settle_complete
    preparing --> cancelled: cancel
    preparing --> cancelled: cancel_empty
    preparing --> completed: complete
    preparing --> completed: complete_settled
    preparing --> ready: ready
    preparing --> ready: reconcile_ready
    preparing --> served: reconcile_served
    preparing --> served: serve
    preparing --> completed: settle_complete
    ready --> cancelled: cancel
    ready --> cancelled: cancel_empty
    ready --> completed: complete
    ready --> completed: complete_settled
    ready --> preparing: reconcile_preparing
    ready --> served: reconcile_served
    ready --> served: serve
    ready --> completed: settle_complete
    served --> cancelled: cancel
    served --> cancelled: cancel_empty
    served --> completed: complete
    served --> completed: complete_settled
    served --> preparing: reconcile_preparing
    served --> ready: reconcile_ready
    served --> completed: settle_complete
```

## Odd edges

- `order` pending -> ready (`ready`): FloCafe main/routes/orders.ts:3919-3926
- `order` pending -> served (`serve`): FloCafe main/routes/orders.ts:3919-3926
- `order` pending -> completed (`complete`): FloCafe main/routes/orders.ts:3919-3926
- `order` preparing -> served (`serve`): FloCafe main/routes/orders.ts:3919-3926
- `order` preparing -> completed (`complete`): FloCafe main/routes/orders.ts:3919-3926
- `order` ready -> completed (`complete`): FloCafe main/routes/orders.ts:3919-3926
- `order` ready -> preparing (`reconcile_preparing`): FloCafe main/services/orders.ts:470-476
- `order` served -> preparing (`reconcile_preparing`): FloCafe main/services/orders.ts:470-476
- `order` served -> ready (`reconcile_ready`): FloCafe main/services/orders.ts:449-460
