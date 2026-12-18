# FloCafe contract: backend surface (part 2)

Part of `contract.md`.

### Settings, i18n, Shell & UI

**`/api/auth`** (`routes/auth.ts`) — 18 routes

```
POST /login
GET /pin-users
POST /pin-login
POST /tenants/select
POST /logout
POST /refresh
GET /me
POST /password/change
POST /pin/change
POST /recover-password
POST /recover-password/cloud/request
GET /recover-password/cloud/verification
GET /recover-password/cloud/status
POST /recover-password/cloud/complete
GET /setup/status
POST /setup/restore
POST /setup/initialize
POST /setup/seed
```

**`/api/staff, /api/users`** (`routes/staff.ts`) — 7 routes

```
GET /
GET /approvers
GET /:id
POST /
PUT /:id
POST /:id/deactivate
POST /:id/reactivate
```

**`/api/settings`** (`routes/settings.ts`) — 75 routes

```
GET /business
PUT /business
GET /tax
PUT /tax
GET /loyalty
PUT /loyalty
GET /discount
PUT /discount
GET /kds
PUT /kds
GET /product-analytics
PUT /product-analytics
GET /pos-sort
GET /customer-display
PUT /customer-display
GET /customer-display/tokens
POST /customer-display/tokens
DELETE /customer-display/tokens/:id
GET /order-numbering
PUT /order-numbering
GET /cloud
PUT /cloud
POST /cloud/register
POST /cloud/test
GET /cloud/account
PUT /cloud/account/preferences
POST /cloud/account/verification
GET /cloud/delete-data/status
POST /cloud/stop-all
POST /cloud/delete-data
POST /cloud/delete-data/cancel
GET /google-drive/qr-menu
PUT /google-drive/qr-menu/preferences
POST /google-drive/qr-menu/generate
POST /google-drive/qr-menu/upload
PUT /google-drive/qr-menu/sharing
GET /google-drive
PUT /google-drive
GET /google-drive/destinations
POST /google-drive/destinations
POST /google-drive/connect
POST /google-drive/disconnect
POST /google-drive/backup-now
GET /google-drive/jobs/:jobId
POST /google-drive/jobs/:jobId/cancel
GET /google-drive/backups
POST /google-drive/restore
GET /cloud-backup
PUT /cloud-backup
GET /dropbox
PUT /dropbox
POST /dropbox/connect
POST /dropbox/disconnect
POST /dropbox/backup-now
GET /dropbox/jobs/:jobId
POST /dropbox/jobs/:jobId/cancel
GET /dropbox/backups
DELETE /dropbox/backups
POST /dropbox/restore
GET /charges
PUT /charges
GET /orders_layout
GET /scheduled_orders_enabled
GET /auto_lock_minutes
GET /offline-mode
PUT /offline-mode
GET /card_transaction_id_required
GET /refunds
PUT /refunds
GET /
GET /bill-templates
GET /printing
PUT /printing
GET /:key
PUT /:key
```

**`/api/pos-info`** (`routes/pos-info.ts`) — 1 routes

```
GET /
```

**`/api/server-app-info`** (`routes/server-app-info.ts`) — 1 routes

```
GET /
```

**`/api/more-apps`** (`routes/more-apps.ts`) — 2 routes

```
GET /
GET /revflo
```

**`/api/authorization`** (`routes/authorization.ts`) — 8 routes

```
GET /catalog
GET /roles
PUT /roles/:role
GET /users
GET /users/:userId
PUT /users/:userId
DELETE /users/:userId/overrides
GET /audit
```

**`/api/sounds`** (`routes/sounds.ts`) — 7 routes

```
GET /
GET /alerts
GET /:id/data
PUT /config
POST /
PUT /:id
DELETE /:id
```

_119 routes in this group._

### Backup, DB, Diagnostics, Support & Recovery

**`/api/db`** (`routes/database.ts`) — 6 routes

```
GET /export
POST /import
POST /backup
POST /restore
GET /download
GET /tables
```

**`/api/db-tools`** (`routes/database-tools.ts`) — 11 routes

```
GET /health-check
POST /apply-safe-fixes
GET /backups
POST /backups/:fileName/delete
GET /local-backup
PUT /local-backup
GET /master-pin/status
POST /master-pin/reset
GET /currency-reset-impact
POST /currency-reset
POST /initialize
```

**`/api/support-ticket`** (`routes/support-ticket.ts`) — 7 routes

```
GET /profile
GET /diagnostics-preview
GET /:clientTicketId/status
POST /
GET /pre-login/profile
GET /pre-login/:clientTicketId/status
POST /pre-login
```

_24 routes in this group._

### Integrations, LAN, Sync, Gateway, Partners

**`/api/secure-network`** (`routes/secure-network.ts`) — 9 routes

```
GET /ca.cer
GET /ca.pem
GET /trust-info
GET /status
PUT /enabled
POST /diagnostics
POST /repair
POST /acknowledge
POST /reset
```

**`/api/gateway`** (`routes/gateway.ts`) — 5 routes

```
GET /status
POST /enroll
POST /verify
PUT /api-access
DELETE /
```

**`/api/connect`** (`routes/connect.ts`) — 8 routes

```
GET /status
PUT /enabled
PUT /server
POST /pairing
POST /pairing/decision
GET /devices
DELETE /devices/:deviceId
DELETE /devices
```

**`/api/channel-orders`** (`routes/channel-orders.ts`) — 13 routes

```
GET /summary
GET /settings
PUT /settings
PUT /pause
POST /simulate
GET /
GET /assists
POST /assists/:id/resolve
GET /:id
POST /:id/accept
POST /:id/reject
POST /:id/payment/confirm
POST /:id/payment/decline
```

**`/api/partners`** (`routes/partners.ts`) — 21 routes

```
GET /
GET /queue
POST /queue/:provider/retry
DELETE /queue/:provider
POST /:provider/connect
PUT /:provider/capabilities
DELETE /:provider
POST /:provider/poll
POST /:provider/menu/sync
POST /mock/simulate-order
GET /mappings/pending
GET /mappings/pending/suggestions
POST /mappings/pending/:id/resolve
POST /availability
GET /orders/:id/meta
GET /orders/:id/money
PUT /orders/:id/money
GET /orders/:id/quotes
GET /orders/:id/deliveries
POST /orders/:id/dispatch
POST /deliveries/:id/cancel
```

**`/api/integrations`** (`routes/integrations.ts`) — 14 routes

```
GET /settings
PUT /settings
GET /keys
POST /keys
PATCH /keys/:id
DELETE /keys/:id
GET /webhooks
POST /webhooks
PATCH /webhooks/:id
DELETE /webhooks/:id
POST /webhooks/:id/secret
POST /webhooks/:id/test
GET /webhooks/:id/deliveries
POST /deliveries/:id/replay
```

_70 routes in this group._

### WhatsApp

**`/api/whatsapp`** (`routes/whatsapp.ts`) — 21 routes

```
GET /status
POST /settings
GET /qr
GET /pairing-code
POST /enable
POST /disable
POST /connect
POST /cancel-pairing
POST /disconnect
POST /send
POST /messages/:messageId/retry
GET /automation
PUT /automation
POST /automation/broadcast
POST /automation/run-sweep
GET /messages
GET /inbox
POST /inbox/:messageId/reply
GET /blocklist
POST /blocklist
DELETE /blocklist/:phone
```

_21 routes in this group._

### AI & MCP

**`/api/ai`** (`routes/ai.ts`) — 14 routes

```
GET /status
GET /settings
PUT /settings
GET /tools
POST /chat
GET /history
GET /history/:id
DELETE /history
GET /proposals
POST /proposals
POST /proposals/:id/apply
POST /proposals/:id/discard
POST /batches/:id/undo
POST /transcribe
```

**`/api/ai/mcp`** (`routes/ai-mcp.ts`) — 3 routes

```
GET /status
PUT /config
POST /rotate
```

_17 routes in this group._

### Demo mode

**`/api/demo`** (`routes/demo.ts`) — 8 routes

```
GET /status
POST /enter
POST /exit
POST /reset
POST /delete
GET /virtual-prints
GET /virtual-prints/:id/pdf
POST /virtual-prints
```

_8 routes in this group._

### IPC handlers (Electron main)

All handlers validate the sender with `isTrustedMainWindowSender` (active main window, current
top-level frame, exact loopback origin and server port). `main/preload.ts` exposes them through
`contextBridge.exposeInMainWorld('electronAPI', ...)`.

Registered in `main/ipc.ts` via `handle(channel, listener)`:

| Channel | Purpose |
|---|---|
| `pick-restore-file` | Native dialog to pick a restore `.db`; returns path + single-use token. |
| `backup-database` | Save dialog + `createBackup()`, Master PIN gated. |
| `restore-backup` | Restore a managed backup, Master PIN gated. |
| `db-health-check` | Run `runHealthCheck()` schema/data checks. |
| `db-apply-safe-fixes` | Apply selected safe schema fixes, Master PIN gated. |
| `db-initialize` | Reset/initialize database with confirmation phrase and Master PIN. |
| `master-pin-status` | Whether Master PIN is set/available. |
| `get-settings` / `set-setting` | Read settings; write only `theme_mode`, `orders_layout` (permission checked). |
| `window-action` | Minimize/maximize/close/refresh window controls. |
| `get-window-state` / `window-ready` | Window state and renderer readiness handshake. |
| `get-application-menu` / `open-application-menu` | Native application menu entries/submenus. |
| `get-kds-info` / `open-kds-window` | KDS URL/port and open KDS window. |
| `get-app-info` | App/version/platform/paths info. |
| `get-log-tail` | Sanitized log tail for support. |
| `report-renderer-error` | Renderer error capture into diagnostics. |
| `get-posthog-bootstrap` | Telemetry bootstrap config. |
| `get-printers` | Enumerate OS printers. |
| `save-html-as-pdf` | Render HTML to PDF buffer (native print). |
| `rasterize-print-document` / `rasterize-kot-document` | Rasterize receipt/KOT for WebUSB printing. |
| `support-open-link` | Open an allowlisted support URL in browser. |
| `whatsapp-get-status` / `whatsapp-open-share` | WhatsApp connection status and share URL opener. |
| `window-document` (ipcMain.on sync) | Register renderer document nonce for readiness. |

Registered in `main/update-ipc.ts` via `registerDirectUpdateIpcHandlers`:

| Channel | Purpose |
|---|---|
| `get-update-status` | Current updater state. |
| `check-for-updates` / `download-update` | Trigger electron-updater check/download. |
| `restart-and-install` | Quit and install downloaded update (Master PIN gated). |
| `updates:get-auto-check` / `updates:set-auto-check` | Auto-check preference (write requires `settings.manage`). |
| `updates:get-beta-channel` / `updates:set-beta-channel` | Beta channel preference. |
| `get-status` | App/server/KDS/server-app/theme/title-bar status snapshot. |
| `set-theme-effective` | Report effective dark/light theme to main. |

Main-to-renderer events: menu action, update status, window state (`onMenuAction`,
`onUpdateStatus`, `onWindowStateChanged` in preload).

