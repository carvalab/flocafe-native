# Spec: Kitchen screen and waiter app, V1

Status: approved by the owner on 2026-12-17, after an interview in the session.

## Objective

The store's multi-device loop, in the MVP:

1. A waiter picks a table on a phone or tablet, adds items (with add-ons and sizes), and sends the order.
2. The kitchen sees the order by station within 1 s, and marks each item as preparing, then ready.
3. The waiter sees that the items are ready. The kitchen marks them served, or the waiter does, if the store grants the permission (FloCafe rule).
4. The cashier takes payment at the POS, as today.

Why: FloCafe has these as 2 separate apps (`frontend/src/app/kds-standalone`, `frontend/src/app/server-standalone`), and they were out of MVP scope. That decision was wrong. Neither app sends PostHog events, so the "5%" for `/kds/` in `usage.md` missed them. The settings tabs show real use: kitchen display 68.7%, server app 45.1%, mobile access 37.2%.

## Decisions (owner)

| Topic | Decision |
|---|---|
| Form | One NSGo binary for every device. Each device picks a role at first start: **POS hub**, **Waiter** or **Kitchen**. The kitchen screen also runs as a web page (`nsgo -target web`). |
| Data | The POS hub is the only place with data. It keeps `flo.db` and serves the API. Waiter and Kitchen devices keep no data and stop when the hub is off, as in FloCafe. |
| Joining | A device finds the hub by itself (mDNS, `_flocafe._tcp`). Then each person logs in with their staff PIN. No QR pairing in V1. |
| Scope | The core loop only (see Objective). |
| Proof | On this PC: hub + native waiter + web kitchen, hidden, end to end. An Android APK is built, not run. |
| Encryption | HTTPS with a key that the hub keeps. A native device trusts the key at its first connect, then pins it (trust on first use). The browser kitchen screen shows a certificate warning once. |

## Capability map

| Module id | Responsibility | Depends on |
|---|---|---|
| `hub` | The HTTP server on the POS: the remote function call, the PIN session, SSE events, mDNS advertising, and serving the web kitchen build | the existing `app/*` functions |
| `role` | The role choice at first start; in the Waiter and Kitchen roles, Go function calls go to the hub, not to a local DB | `hub` |
| `kitchen` | The kitchen screen: tickets by station, preparing and ready, elapsed time, live updates | `hub`, `role` |
| `waiter` | The waiter screen: tables, menu with add-ons and sizes, send, ready items, served | `hub`, `role` |
| `proof` | The end-to-end test with 3 apps, screenshots, the Android APK build | all |

Build order: `hub` + `role` (1 slice) → `kitchen` and `waiter` in parallel → `proof`.

## How it works

- **One function table.** The hub exposes the functions that TSX already calls (`tsx.RegisterFunctions`) at `POST /api/fn/<package>/<name>`, as in `lan.md` section 5. Each role has an allow list: Waiter (tables, menu, create order, add items, send to kitchen, mark served, its own orders), Kitchen (orders for its stations, item status). The POS hub has everything, as today.
- **The user comes from the session, never from the wire.** Today TSX passes `actorID` as the first argument (`settings/guard.go:5`). On the hub, a remote call replaces that argument with the user of the PIN session. A call without a valid session is refused. Permission checks stay in Go (`perm.Require`), with FloCafe's keys (`kitchen.status.update`, `shared/permissions.ts:378`).
- **PIN login on a device** uses the existing staff PIN check and its lockout (`app/staff`). The lockout must hold per user across all devices.
- **Status moves** go only through `app/flows` (the Item machine has `pending`, `preparing`, `ready`, `served`). The kitchen sends the expected status, as FloCafe does (`main/routes/kds.ts:508-520`, `expected_status`), so 2 screens cannot overwrite each other.
- **Live updates:** `GET /events` (SSE) sends "order changed" with an order id and a sequence number. After a reconnect, a client reads the full list again; it never trusts missed events.
- **Kitchen routing** uses the stations and chefs that are already merged (`app/stations`). A chef sees the stations FloCafe would show (`main/services/kds.ts:504-541`, `main/db.ts:6270-6292`).
- **Web kitchen:** the hub serves the `-target web` build at `/kds`. A browser cannot use mDNS, so the person opens the hub's address. In the web build, the Go code runs as WebAssembly in the page, and its calls go to the hub over `fetch`.
- **Reuse:** the `lan/` prototype (pion/mdns fallback, SSE, idempotent order ids) is the starting point. It is not used as is.

## Commands

```
Build hub/native: cd app && CGO_ENABLED=0 go build -trimpath -o /tmp/flocafe .
Build web:        cd app && go tool nsgo build -target web   (to confirm in slice 1)
Build Android:    cd app && go tool nsgo build -target android   (to confirm in slice 1)
Full check:       the merge check in docs/night-plan.md, plus scripts/lan-e2e.sh
```

## Testing strategy

- Go tests for the hub: each role's allow list, a refused call without a session, `actorID` from the wire ignored, PIN lockout across 2 clients, `expected_status` conflict, SSE reconnect.
- A golden against FloCafe's own `kds.ts` route for the item status moves and their refusals.
- TSX tests for the kitchen and waiter screens (one file each, with a fake hub).
- `scripts/lan-e2e.sh`: starts the hub on a DB copy, a waiter client and a headless browser on `/kds`. It sends an order, checks that it shows in the kitchen in under 1 s, marks it ready and served, pays it at the POS, then reads the order with FloCafe's own code.
- All tests on v80 and v161.

## Boundaries

- Always: pure Go, `CGO_ENABLED=0`; FloCafe as the golden; status writes through `app/flows`; files under 1000 lines; heavy runs under `systemd-run` with 2 GB; apps hidden only.
- Ask first: a new direct dependency; a new DB table or column (the DB stays FloCafe-compatible); listening on a port other than the one hub port.
- Never: trust an `actorID` or a role from the client; let a Waiter or Kitchen device open `flo.db`; edit FloCafe, nsgo or nsgo-tsx.

## Success criteria

1. On this PC, a waiter order reaches the web kitchen in under 1 s (median of 10 runs), with the right station split.
2. The kitchen marks it preparing and ready; the waiter sees ready. The kitchen marks it served, or the waiter does, if the store grants the permission (FloCafe rule); the POS takes payment. FloCafe's own code reads the final order and bill without error.
3. A call with no session, a wrong role or a forged `actorID` is refused (tests).
4. 5 wrong PINs on device A lock that user on device B too.
5. Two kitchen screens that move the same item: the second one gets FloCafe's conflict refusal.
6. The full merge check passes on v80 and v161. An Android APK builds.

## Out of scope (deferred)

- Payment on the waiter device: the owner chose the core loop.
- Offline devices and an outbox: the hub is the only place with data.
- QR pairing and device tokens: the owner chose auto-find + PIN.
- The kitchen board/tabs views, the item detail view, partner and drive-through badges: outside the core loop.
- Running on an Android emulator or a real device, and iOS builds: not testable here.
- Other parts of FloCafe's 2 apps (CRM lookup, the waiter's own order history beyond today).

## Open questions

1. Encryption: decided, HTTPS with trust on first use (see Decisions). The remaining risk is a fake hub at the first connect.
2. **Can `nsgo -target web` build the app** when it imports the SQLite packages? If not, the Waiter and Kitchen code must build without `app/store`. Slice 1 finds out.
