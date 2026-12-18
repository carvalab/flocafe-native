# FloCafe contract: backend surface (part 1)

Part of `contract.md`.

## 2. Backend surface

Three Express servers plus an opt-in MCP server run inside the Electron main process. Ports walk
upward on conflict (base 3001/3002/3003, MCP 3004).

- `:3001` main API (`main/server.ts`, routes wired in `main/routes/index.ts`). Every router file is
  mounted under `/api/<name>`; routes below show the mount plus router path.
- `:3002` KDS server (`main/kds-server.ts`): small REST surface + static KDS bundle.
- `:3003` Server App (`main/server-app.ts`): filtered proxy forwarding a fixed path list to
  `http://127.0.0.1:3001/api`, with its own login and role check.
- Local MCP (`main/ai-mcp-http-server.ts`, strict loopback, default off): `POST /mcp`, `ALL /mcp`.
- `/kds` WebSocket upgraded on both `:3001` and `:3002`, shared handler
  `setupKdsWebSocket` in `main/services/kds.ts` (full snapshots, subscribe frames).

Auth: bearer JWT (`Authorization: Bearer`), issued by `POST /api/auth/login` / `pin-login`, shared
signing secret across servers; `requirePermission(id)` checks configurable permissions from
SQLite (`shared/permissions.ts`, `shared/role-permissions.ts`, overrides in
`role_permission_overrides` / `user_permission_overrides`). Some routes add `requireMasterPin`.
Integration API (`/api/integrations/v1`) accepts API keys instead of JWT. Full per-endpoint
permission and parameter detail is in `docs/reference/api.md` (1924 lines, 87 sections).

Route registrations found in source (528 `router.*` routes across 59 files, plus inline routes; one
array-path registration in `bills.ts` adds `POST /api/bills/:id/applyDiscount` and
`POST /api/bills/:id/discount`, so 530 method+path pairs):

### Inline routes registered outside a router (`main/routes/index.ts`)

```text
POST /api/tax/preview
GET  /api/tax/categories
GET  /api/customers-search
GET  /api/crm/lookup
```

### Main server inline (`main/server.ts`)

```text
GET /api/health
GET /       (static frontend export)
```

### KDS server (`main/kds-server.ts`, `:3002`)

```text
GET   /api/health
GET   /api/kds/info
PUT   /api/kds/view
POST  /api/auth/login
GET   /api/auth/pin-users
POST  /api/auth/pin-login
POST  /api/auth/logout
GET   /api/auth/me
POST  /api/auth/password/change
POST  /api/auth/pin/change
GET   /api/sounds
GET   /api/sounds/:id/data
GET   /api/kds/orders
PATCH /api/kds/items/:id/status
GET   /api/categories
GET   /, GET /*splat  (static KDS bundle)
```

### Server App proxy (`main/server-app.ts`, `:3003`)

```text
GET  /api/health
GET  /api/server-app/info
POST /api/auth/login
GET  /api/auth/pin-users
POST /api/auth/pin-login
GET  /api/auth/me
POST /api/auth/password/change
POST /api/auth/pin/change
POST /api/auth/logout
GET  /api/settings/auto_lock_minutes
GET  /api/sounds
GET  /api/sounds/alerts
GET  /api/sounds/:id/data
GET  /api/categories
GET  /api/products
GET  /api/products/:id/image
GET  /api/tables
POST /api/tables/:id/move-order
GET  /api/orders
POST /api/orders
POST /api/orders/:id/items
GET  /api/customers-search
GET  /api/crm/lookup
POST /api/customers
POST /api/printers/print-kot
POST /api/printers/print-bill
GET  /, GET /*splat  (static Server App bundle)
```

### Routes grouped by feature

### Orders, Bills, Payments, Cash

**`/api/orders`** (`routes/orders.ts`) — 20 routes

```
GET /
GET /scheduled
GET /awaiting-payment
GET /by-ticket/:ticket
GET /:id
POST /
PATCH /:id/schedule
POST /:id/release
POST /:id/items
PATCH /:id/status
PATCH /:id/customer
PATCH /:id/convert-to-takeaway
PATCH /:id/discount
POST /:id/discount
PATCH /:id/items/:itemId/discount
POST /:id/items/:itemId/discount
PATCH /:id/items/:itemId/price
PATCH /:orderId/items/:itemId/cancel
PATCH /:orderId/items/:itemId/edit
PATCH /:orderId/items/:itemId/restore
```

**`/api/order-items`** (`routes/order-items.ts`) — 1 routes

```
PATCH /:id/status
```

**`/api/bills`** (`routes/bills.ts`) — 12 routes

```
GET /
GET /:id
GET /order/:orderId
POST /generate
POST /:id/split-check
POST /:id/payment
POST /:id/payments
PATCH /:id/charges
POST /:id/markPrinted
POST /:id/print
GET /:id/print-history
PATCH /:id/payments/:index/method
```

**`/api/refunds`** (`routes/refunds.ts`) — 2 routes

```
POST /
GET /
```

**`/api/cash-closures`** (`routes/cash-closures.ts`) — 5 routes

```
GET /movements
POST /movements
POST /movements/:id/void
POST /
POST /:id/print
```

**`/api/cash-sessions`** (`routes/cash-sessions.ts`) — 5 routes

```
POST /open
GET /open
GET /current/close-preview
GET /current
POST /:id/close
```

**`/api/expenses`** (`routes/expenses.ts`) — 12 routes

```
GET /categories
POST /categories
PATCH /categories/:id
GET /context
GET /summary
GET /
GET /:id
POST /
POST /:id/void
POST /:id/replace
POST /:id/payments
POST /:id/payments/:paymentId/reverse
```

**`/api/reports/order-types`** (`routes/order-type-report.ts`) — 1 routes

```
GET /
```

**`/api/payment-methods`** (`routes/payment-methods.ts`) — 6 routes

```
GET /merge-history
GET /
POST /
PUT /:id
DELETE /:id
POST /:id/merge
```

**`/api/customer-display`** (`routes/customer-display-feed.ts`) — 1 routes

```
GET /feed
```

**`/api/held-orders`** (`routes/held-orders.ts`) — 3 routes

```
GET /
POST /
DELETE /:tableId
```

**`/api/online-payments`** (`routes/online-payments.ts`) — 6 routes

```
GET /
PUT /
GET /manual-methods
POST /manual-methods
PUT /manual-methods/:id
DELETE /manual-methods/:id
```

_74 routes in this group._

### Tables, Floor, QR, Drive-through

**`/api/tables`** (`routes/tables.ts`) — 11 routes

```
GET /
GET /:id
PATCH /floors/:name
DELETE /floors/:name
POST /
PATCH /positions
PUT /:id
POST /:id/deactivate
POST /:id/reactivate
POST /:id/move-order
PATCH /:id/status
```

**`/api/drive-through`** (`routes/drive-through.ts`) — 5 routes

```
GET /config
PUT /config
GET /orders/:id
POST /orders/:id/${path}
GET /stats
```

**`/api/table-qr`** (`routes/table-qr.ts`) — 8 routes

```
GET /
PUT /site
PUT /design
DELETE /design
POST /rotate
PUT /:id/enabled
POST /render
POST /print
```

**`/api/counters`** (`routes/counters.ts`) — 5 routes

```
GET /
GET /:id
POST /
PUT /:id
DELETE /:id
```

_29 routes in this group._

### Menu, Products, Inventory, Supplies, Recipes

**`/api/categories`** (`routes/categories.ts`) — 6 routes

```
GET /
GET /:id
POST /
POST /reorder
PUT /:id
DELETE /:id
```

**`/api/products`** (`routes/products.ts`) — 10 routes

```
GET /
GET /:id/image
GET /:id
POST /fetch-url
POST /
PUT /:id
DELETE /:id
POST /:id/stock
GET /loyalty/global-rate-candidates
POST /loyalty/apply-global-rate
```

**`/api/addon-groups`** (`routes/addon-groups.ts`) — 8 routes

```
GET /
GET /:id
POST /
PUT /:id
DELETE /:id
POST /:groupId/addons
PUT /:groupId/addons/:addonId
DELETE /:groupId/addons/:addonId
```

**`/api/inventory`** (`routes/inventory.ts`) — 1 routes

```
GET /movements
```

**`/api/supplies`** (`routes/supplies.ts`) — 7 routes

```
GET /
POST /
GET /movements
GET /:id
PUT /:id
DELETE /:id
POST /:id/movements
```

**`/api/recipes`** (`routes/recipes.ts`) — 4 routes

```
GET /
GET /product/:productId
PUT /product/:productId
DELETE /product/:productId
```

**`/api/menu-csv`** (`routes/menu-csv.ts`) — 7 routes

```
GET /template/:type
GET /export/categories
GET /export/products
GET /export/addons
POST /import/categories
POST /import/products
POST /import/addons
```

**`/api/inventory-csv`** (`routes/inventory-csv.ts`) — 6 routes

```
GET /template/:type
GET /export/:type
POST /import/supplies
POST /import/recipes
GET /batches
POST /batches/:id/undo
```

**`/api/removal`** (`routes/removal.ts`) — 7 routes

```
GET /catalog/clear
POST /catalog/clear
GET /customer/import-batches
GET /:entity/archived
POST /:entity/bulk
GET /:entity/:id
POST /:entity/:id
```

_56 routes in this group._

### KDS & Kitchen

**`/api/kitchen-stations`** (`routes/kitchen-stations.ts`) — 6 routes

```
GET /
GET /:id
POST /
PUT /:id
PUT /:id/users
DELETE /:id
```

**`/api/kitchen`** (`routes/kitchen.ts`) — 1 routes

```
GET /orders
```

**`/api/kds`** (`routes/kds.ts`) — 6 routes

```
PUT /view
GET /orders
GET /pairing
POST /pairing
GET /display
PATCH /items/:id/status
```

**`/api/kds-info, /api/auth/kds-status`** (`routes/kds-info.ts`) — 1 routes

```
GET /
```

_14 routes in this group._

### Customers & Loyalty

**`/api/customers`** (`routes/customers.ts`) — 10 routes

```
DELETE /admin/cleanup
POST /admin/repair-phones
GET /alerts
GET /
GET /:id
GET /:id/wallet
GET /:id/top-items
POST /import-csv
POST /
PUT /:id
```

**`/api/customers`** (`routes/customer-profile.ts`) — 8 routes

```
GET /birthdays
GET /birthday-perk
PUT /birthday-perk
GET /vehicles/lookup
GET /:id/profile
PUT /:id/profile
POST /:id/vehicles
DELETE /:id/vehicles/:vehicleId
```

_18 routes in this group._

### Tax

**`/api/tax-packs`** (`routes/tax-packs.ts`) — 15 routes

```
GET /
GET /audit
GET /catalog
GET /updates
POST /ensure-country
POST /manual-config
POST /catalog/install
POST /test-calculation
POST /overrides
PUT /overrides/:overrideId
DELETE /overrides/:overrideId
POST /:packId/versions/:versionId/activate
POST /:packId/versions/:versionId/reinstall
POST /:packId/rollback
GET /:packId
```

_15 routes in this group._

### Printing

**`/api/printers`** (`routes/printers.ts`) — 19 routes

```
GET /
GET /detect
GET /supported
GET /discover
GET /:id/status
GET /:id
POST /
PUT /:id
DELETE /:id
POST /:id/set-default
POST /:id/test
POST /kick-drawer
POST /test-active
POST /print-menu
POST /print-bill
POST /print-kot
GET /delivery-slip-payment/:orderId
POST /print-delivery-slip
POST /print-payment-ticket
```

**`/api/print-templates`** (`routes/print-templates.ts`) — 9 routes

```
GET /
POST /
PUT /:id
POST /:id/activate
POST /:id/archive
POST /:id/rollback
GET /:id/payload
GET /:id/export
POST /import
```

_28 routes in this group._

### Reports, Audit, Analytics

**`/api/reports`** (`routes/reports.ts`) — 20 routes

```
GET /daily-stats
GET /summary
GET /financial-summary
GET /tax-components
GET /price-exceptions
GET /sales
GET /topProducts
GET /recentOrders
GET /tables
GET /insights
GET /x-report
POST /x-report/print
GET /z-report
GET /x-report/export
GET /z-report/export
POST /cash-closes/:id/whatsapp
POST /daily-sales/whatsapp
GET /daily-sales/export
GET /daily-invoices/export
GET /customer-sales/export
```

**`/api/diagnostics`** (`routes/diagnostics.ts`) — 9 routes

```
POST /event
POST /capture
GET /health
GET /runtime-summary
GET /doctor
POST /doctor/actions/:actionId
GET /recent
DELETE /recent
GET /support-bundle
```

**`/api/audit`** (`routes/audit.ts`) — 5 routes

```
GET /
GET /facets
GET /export
POST /prune
GET /:id
```

**`/api/reports/partners`** (`routes/partner-report.ts`) — 1 routes

```
GET /
```

_35 routes in this group._

