# FloCafe contract for a rewrite

Source: `FLOCAFE_DIR` at commit `c71c7e10` (read only). This file is the behaviour a rewrite must
reproduce: database schema, backend surface, screens, native pieces, money/tax rules, and code size
per feature. Deeper details live in FloCafe `docs/reference/api.md` and `docs/architecture/*.md`.

Stack as pinned: Electron main process (`main/`), Next.js 16.5 static-export frontend
(`frontend/src`), Express API on `:3001`, standalone KDS server on `:3002`, Server App proxy on
`:3003`, `better-sqlite3` database `flo.db` in WAL mode, ESC/POS printing, `ws` for KDS
WebSocket, `bonjour-service` for mDNS, `decimal.js` for tax, `electron-updater` for updates,
`baileys` for WhatsApp, `@googleapis/drive` and Dropbox for cloud backup, `exceljs` for exports,
`posthog-node` for telemetry. `gateway/` is a separate small deployment (Caddy + node, 3.5k lines).

## 1. Database schema

- File: `main/db.ts` (13k lines) plus `main/db-extra-migrations.ts` (AI and partner migrations 141-160).
- Version tracking: `PRAGMA user_version` is the source of truth. `MIGRATIONS` in `main/db.ts` is an
  append-only array of `{ version, name, up }`; source has 160 entries (1 `initial_schema` .. 140 in
  `main/db.ts`, 141-160 built in `db-extra-migrations.ts` and spread into the array). Never reorder,
  renumber or edit a shipped entry. `getCurrentSchemaVersion()` reads `user_version`.
- Backups also stamp `_flo_meta` (`schema_version`, `app_version`, `backup_created_at`) and set
  `user_version` on the snapshot. A newer-than-build database throws `SchemaVersionMismatchError`
  and enters downgrade recovery (`main/downgrade-recovery.ts`). A missing database with the
  `.flo-db-initialized` marker refuses silent recreation.
- Pragmas on open: `journal_mode=WAL`, `synchronous=NORMAL`, `busy_timeout=5000`,
  `foreign_keys=OFF` during migrations then `ON`.
- Fresh install schema reconstructed by running `initDatabase()` on an empty `userData` directory:
  126 objects (tables + views) at schema v160. Full column list below (`PRAGMA table_info` order,
  type, not-null, default, PK).

| Table | Purpose | Columns |
|---|---|---|
| `addon_group_product` | Join table: product to add-on group (which groups a product offers). | product_id TEXT NOT NULL PK, addon_group_id TEXT NOT NULL PK |
| `addon_groups` | Add-on groups (required/min/max selection) per product/category. | id TEXT PK, name TEXT NOT NULL, description TEXT, is_required INTEGER DEFAULT 0, min_selection INTEGER DEFAULT 0, max_selection INTEGER DEFAULT 1, allow_multiple_quantities INTEGER DEFAULT 0, is_active INTEGER DEFAULT 1, sort_order INTEGER DEFAULT 0, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `addons` | Add-on items with price and optional tax category. | id TEXT PK, addon_group_id TEXT NOT NULL, name TEXT NOT NULL, price REAL NOT NULL DEFAULT 0, max_quantity INTEGER DEFAULT NULL, tax_category_id TEXT DEFAULT NULL, tax_behavior TEXT DEFAULT 'country_default', inherit_parent_tax_category INTEGER DEFAULT 1, is_active INTEGER DEFAULT 1, sort_order INTEGER DEFAULT 0, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, track_inventory INTEGER DEFAULT 0, stock_quantity REAL DEFAULT 0, low_stock_threshold REAL DEFAULT 0 |
| `ai_batches` | Applied AI proposal batches with inverse/applied JSON for undo. | id TEXT PK, proposal_id TEXT NOT NULL, user_id TEXT NOT NULL, model_id TEXT NOT NULL, inverse_json TEXT NOT NULL, applied_json TEXT NOT NULL, created_at TEXT NOT NULL, undone_at TEXT |
| `ai_capability_assignments` | Maps AI capabilities (chat, vision, etc.) to provider/model. | capability TEXT PK, provider_id TEXT NOT NULL, model TEXT NOT NULL, fallbacks_json TEXT NOT NULL DEFAULT '[]', enabled INTEGER NOT NULL DEFAULT 1, updated_at TEXT NOT NULL |
| `ai_confirmations` | Pending AI action confirmations awaiting user approval. | id TEXT PK, user_id TEXT NOT NULL, conversation_id TEXT, message_id TEXT, run_id TEXT, tool_id TEXT NOT NULL, args_json TEXT NOT NULL, args_hash TEXT NOT NULL, preview_json TEXT NOT NULL, state_hash TEXT NOT NULL, customer_id TEXT, status TEXT NOT NULL DEFAULT 'pending', result_json TEXT, error_code TEXT, error_message TEXT, created_at TEXT NOT NULL, expires_at TEXT NOT NULL, decided_at TEXT |
| `ai_conversations` | AI chat conversations (title, timestamps, owner). | id TEXT PK, user_id TEXT NOT NULL, title TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, updated_at TEXT NOT NULL, context_kind TEXT NOT NULL DEFAULT 'general', summary TEXT, summarized_through TEXT |
| `ai_generated_assets` | AI-generated image assets (bytes/metadata). | id TEXT PK, user_id TEXT NOT NULL, operation TEXT NOT NULL, prompt TEXT NOT NULL, provider_kind TEXT NOT NULL, model TEXT NOT NULL, mime_type TEXT NOT NULL, byte_size INTEGER NOT NULL, data BLOB NOT NULL, aspect TEXT, source_asset_id TEXT, source_product_id TEXT, revised_prompt TEXT, estimated_cost_micros INTEGER, reported_cost_micros INTEGER, usage_id TEXT, created_at TEXT NOT NULL |
| `ai_messages` | AI conversation messages, tool calls and usage links. | id TEXT PK, conversation_id TEXT NOT NULL, role TEXT NOT NULL, content TEXT NOT NULL, model_id TEXT, created_at TEXT NOT NULL, ui_spec TEXT, input_tokens INTEGER, output_tokens INTEGER, cost_micros INTEGER, trace TEXT, fallback TEXT |
| `ai_model_pricing` | Model pricing table for AI cost display. | provider_kind TEXT NOT NULL PK, model_id TEXT NOT NULL PK, source TEXT NOT NULL PK, input_per_million REAL, output_per_million REAL, cached_input_per_million REAL, image_price REAL, updated_at TEXT NOT NULL |
| `ai_proposals` | AI-proposed changes (menu, inventory, etc.) awaiting acceptance. | id TEXT PK, user_id TEXT NOT NULL, run_id TEXT NOT NULL, model_id TEXT NOT NULL, status TEXT NOT NULL, changes_json TEXT NOT NULL, created_at TEXT NOT NULL, applied_at TEXT |
| `ai_provider_models` | Models available per configured AI provider. | provider_id TEXT NOT NULL PK, model_id TEXT NOT NULL PK, metadata_json TEXT NOT NULL DEFAULT '{}', capabilities_json TEXT NOT NULL DEFAULT '{}', updated_at TEXT NOT NULL |
| `ai_providers` | Configured AI provider connections (credentials in secure storage). | id TEXT PK, name TEXT NOT NULL, kind TEXT NOT NULL, base_url TEXT NOT NULL DEFAULT '', organization_id TEXT, project_id TEXT, custom_model_id TEXT, status TEXT NOT NULL DEFAULT 'unconfigured', is_default INTEGER NOT NULL DEFAULT 0, consent_at TEXT, last_test_at TEXT, last_test_result TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL |
| `ai_tool_calls` | Audit of AI tool invocations with args/results summary. | id TEXT PK, user_id TEXT NOT NULL, run_id TEXT, tool_id TEXT NOT NULL, arguments_json TEXT NOT NULL DEFAULT '{}', status TEXT NOT NULL, error_code TEXT, duration_ms INTEGER NOT NULL DEFAULT 0, confirmation_id TEXT, model_id TEXT, created_at TEXT NOT NULL |
| `ai_usage` | AI token usage, cost and credit accounting per request. | id TEXT PK, user_id TEXT NOT NULL, provider TEXT NOT NULL, model_id TEXT NOT NULL, cost_micros INTEGER NOT NULL DEFAULT 0, input_tokens INTEGER NOT NULL DEFAULT 0, output_tokens INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, ui_status TEXT, image_count INTEGER NOT NULL DEFAULT 0, capability TEXT, cached_tokens INTEGER, tokens_reported INTEGER, estimated_cost_micros INTEGER, reported_cost_micros INTEGER, duration_ms INTEGER, status TEXT NOT NULL DEFAULT 'ok', error_code TEXT, tool_call_count INTEGER NOT NULL DEFAULT 0, source TEXT NOT NULL DEFAULT 'byok', fallback_from TEXT, credits_charged_micro INTEGER |
| `api_keys` | Integration API keys (hash, scopes, accountable user). | id TEXT PK, label TEXT NOT NULL, key_hash TEXT NOT NULL, scopes TEXT NOT NULL, external_system TEXT NOT NULL DEFAULT '', created_by TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, last_used_at TEXT, revoked_at TEXT |
| `audit_log` | Append-only audit log (triggers block update/delete outside prune window). | id INTEGER PK, occurred_at TEXT NOT NULL, actor_type TEXT NOT NULL, actor_id TEXT, actor_name TEXT, actor_role TEXT, category TEXT NOT NULL, action TEXT NOT NULL, entity_type TEXT NOT NULL, entity_id TEXT, entity_name TEXT, severity TEXT NOT NULL, outcome TEXT NOT NULL, source TEXT NOT NULL, terminal TEXT, amount REAL, order_ref TEXT, correlation_id TEXT, changes_json TEXT, details_json TEXT, search_text TEXT NOT NULL DEFAULT '' |
| `audit_log_fts` | FTS5 trigram index over audit_log.search_text (shadow tables follow). | search_text  |
| `audit_log_fts_config` | FTS5 shadow tables for audit_log. | k  NOT NULL PK, v  |
| `audit_log_fts_data` | FTS5 shadow tables for audit_log. | id INTEGER PK, block BLOB |
| `audit_log_fts_docsize` | FTS5 shadow tables for audit_log. | id INTEGER PK, sz BLOB |
| `audit_log_fts_idx` | FTS5 shadow tables for audit_log. | segid  NOT NULL PK, term  NOT NULL PK, pgno  |
| `audit_prune_window` | Single-row marker present only during audit pruning. | id INTEGER PK, prune_before TEXT NOT NULL |
| `auth_audit_log` | Login/logout/recovery/audit events with IP and outcome. | id INTEGER PK, user_id TEXT, event_type TEXT NOT NULL, outcome TEXT NOT NULL, ip_address TEXT, details_json TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `authorization_audit_log` | Changes to roles and permissions. | id INTEGER PK, batch_id TEXT NOT NULL, actor_user_id TEXT NOT NULL, target_type TEXT NOT NULL, target_id TEXT NOT NULL, permission_id TEXT NOT NULL, previous_effect TEXT, next_effect TEXT, details_json TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `bill_items` | Per-guest split line items for bills. | bill_id INTEGER NOT NULL PK, order_item_id INTEGER NOT NULL PK, quantity INTEGER NOT NULL |
| `bills` | Bills/invoices: totals, payments, balance, charges, rounding. | id INTEGER PK, bill_number TEXT NOT NULL, order_id INTEGER NOT NULL, customer_id TEXT, subtotal REAL DEFAULT 0, tax_amount REAL DEFAULT 0, tax_breakdown TEXT, tax_snapshot TEXT DEFAULT NULL, discount_amount REAL DEFAULT 0, discount_type TEXT, discount_value REAL, discount_reason TEXT, delivery_charge REAL DEFAULT 0, packaging_charge REAL DEFAULT 0, service_charge REAL DEFAULT 0, charges_breakdown TEXT, round_off REAL DEFAULT 0, total REAL DEFAULT 0, paid_amount REAL DEFAULT 0, balance REAL DEFAULT 0, payment_status TEXT DEFAULT 'unpaid', payment_details TEXT, paid_at TEXT, printed_at TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, split_group_id TEXT, split_label TEXT, archived_at TEXT, loyalty_reversed_at TEXT |
| `cash_closures` | Day/cash close records and Z-report snapshots. | id INTEGER PK, scope TEXT NOT NULL DEFAULT 'day', business_date TEXT NOT NULL, period_start TEXT NOT NULL, period_end TEXT NOT NULL, opening_float_cents INTEGER NOT NULL DEFAULT 0, expected_cash_cents INTEGER NOT NULL, counted_cash_cents INTEGER NOT NULL, variance_cents INTEGER NOT NULL, gross_collected_cents INTEGER NOT NULL, refunded_cents INTEGER NOT NULL, net_collected_cents INTEGER NOT NULL, bill_count INTEGER NOT NULL, refund_count INTEGER NOT NULL, payment_methods_json TEXT NOT NULL DEFAULT '[]', staff_sales_json TEXT NOT NULL DEFAULT '[]', tax_components_json TEXT NOT NULL DEFAULT '[]', z_number INTEGER NOT NULL, closed_by TEXT NOT NULL, notes TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, pay_in_cents INTEGER NOT NULL DEFAULT 0, pay_out_cents INTEGER NOT NULL DEFAULT 0, safe_drop_cents INTEGER NOT NULL DEFAULT 0, cash_movements_json TEXT NOT NULL DEFAULT '[]', extras_json TEXT |
| `cash_drawer_movements` | Manual cash drawer in/out movements. | id INTEGER PK, business_date TEXT NOT NULL, movement_type TEXT NOT NULL, amount_cents INTEGER NOT NULL, reason TEXT, created_by TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, voided_at TEXT, voided_by TEXT, void_reason TEXT, cash_session_id INTEGER |
| `cash_sessions` | Shift/cash sessions per staff, opening float and closing counts. | id INTEGER PK, opened_by TEXT NOT NULL, opened_by_name TEXT NOT NULL DEFAULT '', opened_at TEXT NOT NULL, opening_float_cents INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'open', closed_at TEXT, closed_by TEXT, closure_id INTEGER |
| `categories` | Menu categories (soft delete via deleted_at). | id TEXT PK, name TEXT NOT NULL, description TEXT, image_url TEXT, sort_order INTEGER DEFAULT 0, is_active INTEGER DEFAULT 1, parent_id TEXT, slug TEXT, color TEXT, icon TEXT, deleted_at TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `category_addon_groups` | Join table: add-on group offered by category. | category_id TEXT NOT NULL PK, addon_group_id TEXT NOT NULL PK |
| `channel_orders` | Incoming online channel orders inbox (pending/accepted/rejected/expired). | id TEXT PK, gateway_order_id TEXT NOT NULL, source TEXT NOT NULL, order_type TEXT NOT NULL, table_id TEXT, display_number TEXT NOT NULL, customer_name TEXT, customer_phone TEXT, note TEXT, payload_json TEXT NOT NULL, estimated_subtotal REAL NOT NULL DEFAULT 0, currency TEXT NOT NULL DEFAULT '', status TEXT NOT NULL DEFAULT 'pending_review', reason TEXT, reason_note TEXT, last_error TEXT, payment_state TEXT NOT NULL DEFAULT 'pay_later', order_id INTEGER, edited INTEGER NOT NULL DEFAULT 0, received_at TEXT NOT NULL, expires_at TEXT NOT NULL, decided_at TEXT, decided_by TEXT, via_gateway INTEGER NOT NULL DEFAULT 0, gateway_synced_status TEXT |
| `cloud_sync_outbox` | Outbox queue for cloud sync operations. | id TEXT PK, event_type TEXT NOT NULL, entity_type TEXT, entity_id TEXT, payload TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending', attempt_count INTEGER NOT NULL DEFAULT 0, next_attempt_at TEXT, last_error TEXT, delivered_at TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `counters` | Ordering counters (multi-counter setup). | id TEXT PK, name TEXT NOT NULL, role TEXT NOT NULL, is_active INTEGER NOT NULL DEFAULT 1, sort_order INTEGER NOT NULL DEFAULT 0, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `country_pack_versions` | Signed/versioned copies of installed tax packs. | id TEXT PK, pack_id TEXT NOT NULL, version TEXT NOT NULL, schema_version INTEGER NOT NULL, manifest_json TEXT NOT NULL, pack_json TEXT NOT NULL, digest TEXT, signature TEXT, effective_from TEXT NOT NULL, effective_to TEXT, min_flo_version TEXT NOT NULL, published_at TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'staged', created_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `country_packs` | Installed country tax packs and active version pointer. | id TEXT PK, publisher TEXT NOT NULL, country TEXT NOT NULL, jurisdiction TEXT NOT NULL, active_version_id TEXT, status TEXT NOT NULL DEFAULT 'installed', disclaimer_acknowledged_at TEXT, disclaimer_acknowledged_by TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `customer_display_tokens` | Pairing tokens for customer-facing display screens. | id TEXT PK, token_hash TEXT NOT NULL, label TEXT NOT NULL, created_by TEXT, created_at TEXT NOT NULL, last_seen_at TEXT, revoked_at TEXT |
| `customer_vehicles` | Customer vehicles (drive-through). | id TEXT PK, customer_id TEXT NOT NULL, plate TEXT, make TEXT, model TEXT, colour TEXT, nickname TEXT, is_default INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, updated_at TEXT NOT NULL |
| `customers` | Customer master data, balances, tags, anonymization fields. | id TEXT PK, name TEXT NOT NULL, email TEXT, phone TEXT, country_code TEXT DEFAULT '+91', address TEXT, notes TEXT, tag_counts TEXT DEFAULT NULL, is_active INTEGER DEFAULT 1, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, anonymized_at TEXT DEFAULT NULL, import_batch_id TEXT DEFAULT NULL, birthday TEXT, anniversary TEXT, nickname TEXT, marketing_consent INTEGER, marketing_consent_at TEXT, marketing_consent_channel TEXT, dietary_note TEXT |
| `customers_search_fts` | FTS5 index over customer search columns (shadow tables follow). | name , phone , phone_digits  |
| `customers_search_fts_config` | FTS5 shadow tables for customers_search. | k  NOT NULL PK, v  |
| `customers_search_fts_data` | FTS5 shadow tables for customers_search. | id INTEGER PK, block BLOB |
| `customers_search_fts_docsize` | FTS5 shadow tables for customers_search. | id INTEGER PK, sz BLOB |
| `customers_search_fts_idx` | FTS5 shadow tables for customers_search. | segid  NOT NULL PK, term  NOT NULL PK, pgno  |
| `delivery_job_events` | Event timeline for delivery jobs. | id INTEGER PK, job_id TEXT NOT NULL, provider TEXT NOT NULL, event_id TEXT NOT NULL, status TEXT NOT NULL, payload_json TEXT, occurred_at TEXT |
| `delivery_jobs` | Delivery job state for partner/delivery orders. | id TEXT PK, order_id INTEGER NOT NULL, provider TEXT NOT NULL, external_id TEXT, status TEXT NOT NULL DEFAULT 'requested', rider_name TEXT, rider_phone TEXT, rider_vehicle TEXT, tracking_url TEXT, quote_minor INTEGER, customer_fee_minor INTEGER NOT NULL DEFAULT 0, partner_fee_minor INTEGER NOT NULL DEFAULT 0, eta_at TEXT, proof_code TEXT, failure_reason TEXT, requested_at TEXT, picked_up_at TEXT, delivered_at TEXT, created_at TEXT, updated_at TEXT |
| `diagnostics_delivery_gaps` | Gaps in diagnostics telemetry delivery. | reason_code TEXT PK, count INTEGER NOT NULL, first_occurred_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, last_occurred_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL |
| `diagnostics_hourly_aggregates` | Aggregated diagnostics counters by hour. | aggregate_key TEXT PK, capture_point TEXT NOT NULL, reason_code TEXT NOT NULL, classification TEXT NOT NULL, operation TEXT NOT NULL, stage TEXT NOT NULL, outcome TEXT NOT NULL, window_start TEXT NOT NULL, count INTEGER NOT NULL, first_occurred_at TEXT NOT NULL, last_occurred_at TEXT NOT NULL, app_version TEXT NOT NULL, app_build TEXT NOT NULL, platform TEXT NOT NULL, examples_json TEXT NOT NULL DEFAULT '[]', facts_json TEXT NOT NULL DEFAULT '{}', updated_at TEXT NOT NULL |
| `expense_categories` | Expense categories. | id TEXT PK, name TEXT NOT NULL, name_key TEXT NOT NULL, is_active INTEGER NOT NULL DEFAULT 1, created_by TEXT NOT NULL, updated_by TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL |
| `expense_mutations` | Idempotency/audit of expense mutations. | actor_user_id TEXT NOT NULL PK, idempotency_key TEXT NOT NULL PK, operation TEXT NOT NULL, resource_id TEXT NOT NULL, request_hash TEXT NOT NULL, response_json TEXT NOT NULL, created_at TEXT NOT NULL |
| `expense_payments` | Payment lines attached to expenses. | id TEXT PK, expense_id TEXT NOT NULL, amount_minor INTEGER NOT NULL, method TEXT NOT NULL, business_date TEXT NOT NULL, reversal_of TEXT, reason TEXT, cash_movement_id INTEGER, created_by TEXT NOT NULL, created_at TEXT NOT NULL, reference TEXT |
| `expenses` | Operating expenses with payment methods and references. | id TEXT PK, category_id TEXT NOT NULL, category_name TEXT NOT NULL, description TEXT NOT NULL, payee TEXT, notes TEXT, amount_minor INTEGER NOT NULL, currency_code TEXT NOT NULL, incurred_on TEXT NOT NULL, created_by TEXT NOT NULL, created_at TEXT NOT NULL, replaces_expense_id TEXT, voided_at TEXT, voided_by TEXT, void_reason TEXT |
| `held_orders` | Held carts/orders with charge selections. | id TEXT PK, table_id TEXT NOT NULL, items TEXT NOT NULL, customer_id TEXT, guest_count INTEGER DEFAULT 1, order_notes TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, waived_charge_ids TEXT NOT NULL DEFAULT '[]', opted_in_charge_ids TEXT NOT NULL DEFAULT '[]' |
| `installed_print_templates` | Installed (pack-signed) compliance print templates. | template_id TEXT PK, pack_id TEXT NOT NULL, pack_version_id TEXT NOT NULL, country TEXT NOT NULL, jurisdiction TEXT NOT NULL, display_name TEXT NOT NULL, paper_widths_json TEXT NOT NULL, renderer_json TEXT NOT NULL, template_payload_json TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'installed', created_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `integration_events` | Domain event stream for webhooks/integrations (capped 20k/14d). | seq INTEGER PK, id TEXT NOT NULL, type TEXT NOT NULL, version INTEGER NOT NULL DEFAULT 1, occurred_at TEXT NOT NULL, actor_type TEXT NOT NULL, actor_id TEXT, actor_role TEXT, correlation_id TEXT, data_json TEXT NOT NULL |
| `integration_idempotency` | Saved answers to integration API writes (1 day). | api_key_id TEXT NOT NULL PK, idempotency_key TEXT NOT NULL PK, request_hash TEXT NOT NULL, status_code INTEGER, response_json TEXT, created_at TEXT NOT NULL |
| `integration_mappings` | Links POS records to external system ids. | entity_type TEXT NOT NULL PK, entity_id TEXT NOT NULL, external_system TEXT NOT NULL PK, external_id TEXT NOT NULL PK, last_synced_hash TEXT, updated_at TEXT NOT NULL |
| `integration_order_origins` | Which external system/API key created an order. | order_id INTEGER PK, external_system TEXT NOT NULL, api_key_id TEXT NOT NULL, created_at TEXT NOT NULL |
| `inventory_csv_batches` | Undo ledger for inventory CSV imports. | id TEXT PK, kind TEXT NOT NULL, created_by TEXT NOT NULL, created_at TEXT NOT NULL, undone_at TEXT, payload TEXT NOT NULL |
| `inventory_movements` | Inventory ledger: stock movements per product/variant/supply. | id INTEGER PK, product_id TEXT DEFAULT NULL, quantity_delta REAL NOT NULL, movement_type TEXT NOT NULL, reference_type TEXT, reference_id TEXT, reason TEXT, actor_user_id TEXT NOT NULL, stock_after REAL NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, imported_by_user_id TEXT, import_batch_id TEXT, source_actor_user_id TEXT, source_reference_type TEXT, source_reference_id TEXT, source_reason TEXT, source_created_at TEXT, variant_id TEXT DEFAULT NULL, addon_id TEXT DEFAULT NULL |
| `kds_pairing_tokens` | Pairing tokens for standalone/KDS/mobile clients. | id TEXT PK, token TEXT NOT NULL, station_id TEXT, expires_at TEXT NOT NULL, created_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `kitchen_stations` | Kitchen stations and their category assignments. | id TEXT PK, name TEXT NOT NULL, description TEXT, category_ids TEXT, printer_id TEXT, printer_ip TEXT, printer_port INTEGER DEFAULT 9100, printer_name TEXT, is_active INTEGER DEFAULT 1, sort_order INTEGER DEFAULT 0, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `local_diagnostics` | Locally stored diagnostics events. | id INTEGER PK, event_code TEXT NOT NULL, severity TEXT NOT NULL, error_class TEXT NOT NULL, signature TEXT NOT NULL, summary TEXT NOT NULL, metadata_json TEXT, occurred_at TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `loyalty_ledger` | Customer loyalty credit/debit ledger (points and wallet value). | id INTEGER PK, customer_id TEXT NOT NULL, bill_id INTEGER, type TEXT NOT NULL, amount REAL NOT NULL, description TEXT, expires_at TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `manual_payment_methods` | Owner-configured manual-confirm online payment methods. | id TEXT PK, name TEXT NOT NULL, instructions TEXT NOT NULL DEFAULT '', payment_url TEXT, qr_kind TEXT NOT NULL DEFAULT 'none', qr_account TEXT, qr_payee_name TEXT, sort_order INTEGER NOT NULL DEFAULT 0, enabled INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL, updated_at TEXT NOT NULL |
| `menu_field_changes` | When each menu field group last changed (sync). | entity_type TEXT NOT NULL PK, entity_id TEXT NOT NULL PK, field_group TEXT NOT NULL PK, changed_at TEXT NOT NULL |
| `merchant_print_templates` | Merchant-authored print templates. | id TEXT PK, business_id TEXT NOT NULL DEFAULT 'local', name TEXT NOT NULL, origin TEXT NOT NULL DEFAULT 'created', derived_from TEXT, document_type TEXT NOT NULL DEFAULT 'receipt', schema_version INTEGER NOT NULL DEFAULT 1, payload_json TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'draft', previous_payload_json TEXT, checksum TEXT NOT NULL DEFAULT '', created_by TEXT, updated_by TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `notification_sounds` | Uploaded alert sounds (base64 audio). | id TEXT PK, name TEXT NOT NULL, mime_type TEXT NOT NULL, size_bytes INTEGER NOT NULL, sha256 TEXT NOT NULL, duration_ms INTEGER NOT NULL, data_base64 TEXT NOT NULL, created_by TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL |
| `online_payment_attempts` | Hosted online payment checkout attempts. | id TEXT PK, channel_order_id TEXT NOT NULL, provider_id TEXT NOT NULL, provider_reference TEXT NOT NULL, amount_minor TEXT NOT NULL, currency TEXT NOT NULL, status TEXT NOT NULL, checkout_url TEXT, expires_at TEXT NOT NULL, last_checked_at TEXT, provider_event_id TEXT, refund_reference TEXT, last_error TEXT, customer_reference TEXT, claimed_at TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL |
| `online_payment_events` | Deduped provider webhook/status events for online payments. | provider_id TEXT NOT NULL PK, event_id TEXT NOT NULL PK, received_at TEXT NOT NULL, processed_at TEXT |
| `order_audit_log` | Per-order action audit trail with actor and item index. | id INTEGER PK, order_id INTEGER NOT NULL, order_item_id INTEGER, actor_user_id TEXT NOT NULL, action TEXT NOT NULL, details_json TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `order_drive_through` | Drive-through metadata per order (vehicle, curbside). | order_id INTEGER PK, lane TEXT, call_out_name TEXT, vehicle_colour TEXT, vehicle_make TEXT, vehicle_model TEXT, vehicle_plate TEXT, customer_vehicle_id TEXT, arrived_at TEXT, handed_off_at TEXT, created_at TEXT NOT NULL |
| `order_idempotency` | Idempotency keys for order creation. | user_id TEXT NOT NULL PK, idempotency_key TEXT NOT NULL PK, request_hash TEXT NOT NULL, response_json TEXT NOT NULL, created_at TEXT NOT NULL |
| `order_item_addons` | Selected add-ons per order item (snapshot). | id INTEGER PK, order_item_id INTEGER NOT NULL, addon_id TEXT, addon_name TEXT NOT NULL, price NUMERIC NOT NULL DEFAULT 0, quantity INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL, inventory_deducted_quantity REAL NOT NULL DEFAULT 0 |
| `order_items` | Order line items: qty, unit price, discount, tax snapshot, status. | id INTEGER PK, order_id INTEGER NOT NULL, product_id TEXT NOT NULL, product_name TEXT NOT NULL, product_sku TEXT, unit_price REAL NOT NULL, quantity INTEGER NOT NULL DEFAULT 1, inventory_deducted_quantity REAL NOT NULL DEFAULT 0, inventory_product_id TEXT DEFAULT NULL, subtotal REAL NOT NULL, tax_amount REAL DEFAULT 0, tax_breakdown TEXT, tax_snapshot TEXT DEFAULT NULL, tax_type TEXT, discount_amount REAL DEFAULT 0, total REAL NOT NULL, variant_selection TEXT, modifier_selection TEXT, special_instructions TEXT, status TEXT DEFAULT 'pending', created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, voided_at TEXT DEFAULT NULL, recipe_snapshot TEXT DEFAULT NULL, variant_id TEXT DEFAULT NULL, inventory_variant_id TEXT DEFAULT NULL, price_overridden INTEGER NOT NULL DEFAULT 0, original_unit_price REAL, price_override_reason TEXT, price_overridden_by TEXT, price_overridden_at TEXT, ingredient_cost REAL DEFAULT NULL, ingredient_cost_known INTEGER NOT NULL DEFAULT 0, requires_kitchen INTEGER NOT NULL DEFAULT 1 |
| `orders` | Orders: table/counter, totals, status, charges, schedule, delivery fields. | id INTEGER PK, order_number TEXT NOT NULL, table_id TEXT, customer_id TEXT, user_id TEXT, type TEXT DEFAULT 'takeaway', delivery_address TEXT DEFAULT NULL, expected_payment_method TEXT DEFAULT NULL, delivery_note TEXT DEFAULT NULL, guest_count INTEGER, special_instructions TEXT, packaging_charge REAL DEFAULT 0, delivery_charge REAL DEFAULT 0, service_charge REAL DEFAULT 0, charges_breakdown TEXT, status TEXT DEFAULT 'pending', subtotal REAL DEFAULT 0, tax_amount REAL DEFAULT 0, tax_breakdown TEXT, tax_snapshot TEXT DEFAULT NULL, packaging_tax_category_id TEXT DEFAULT NULL, delivery_tax_category_id TEXT DEFAULT NULL, service_charge_tax_category_id TEXT DEFAULT NULL, discount_amount REAL DEFAULT 0, discount_type TEXT, discount_value REAL, discount_reason TEXT, round_off REAL DEFAULT 0, total REAL DEFAULT 0, cooking_started_at TEXT, ready_at TEXT, served_at TEXT, completed_at TEXT, cancelled_at TEXT, cancellation_reason TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, online_platform TEXT DEFAULT NULL, external_order_id TEXT DEFAULT NULL, expected_payment_method_id INTEGER DEFAULT NULL, scheduled_for TEXT DEFAULT NULL, release_status TEXT NOT NULL DEFAULT 'released', released_at TEXT DEFAULT NULL, release_blocked_reason TEXT DEFAULT NULL, checkout_stage TEXT NOT NULL DEFAULT 'paid', dispatch_policy TEXT NOT NULL DEFAULT 'immediate', fulfilled_by TEXT |
| `orders_search_fts` | FTS5 index over orders search columns (shadow tables follow). | order_number  |
| `orders_search_fts_config` | FTS5 shadow tables for orders_search. | k  NOT NULL PK, v  |
| `orders_search_fts_data` | FTS5 shadow tables for orders_search. | id INTEGER PK, block BLOB |
| `orders_search_fts_docsize` | FTS5 shadow tables for orders_search. | id INTEGER PK, sz BLOB |
| `orders_search_fts_idx` | FTS5 shadow tables for orders_search. | segid  NOT NULL PK, term  NOT NULL PK, pgno  |
| `partner_connections` | Partner hub connection credentials/state per partner. | provider TEXT PK, enabled INTEGER NOT NULL DEFAULT 0, capabilities_json TEXT NOT NULL DEFAULT '{}', store_ref TEXT, status TEXT NOT NULL DEFAULT 'disconnected', last_sync_at TEXT, last_error TEXT, created_at TEXT, updated_at TEXT |
| `partner_menu_mappings` | Mapping from partner menu items to local products. | id TEXT PK, provider TEXT NOT NULL, kind TEXT NOT NULL, external_id TEXT NOT NULL, product_id TEXT, variant_id TEXT, addon_id TEXT, created_at TEXT |
| `partner_order_meta` | Partner-specific order metadata. | channel_order_id TEXT PK, provider TEXT NOT NULL, external_order_id TEXT NOT NULL, fulfilled_by TEXT NOT NULL, pickup_code TEXT, payment TEXT NOT NULL, created_at TEXT |
| `partner_order_money` | Partner order money breakdown (fees, payouts). | channel_order_id TEXT PK, commission_minor INTEGER NOT NULL DEFAULT 0, delivery_cost_minor INTEGER NOT NULL DEFAULT 0, rider_cash_returned_minor INTEGER NOT NULL DEFAULT 0, payout_expected_minor INTEGER, source TEXT NOT NULL DEFAULT 'owner', updated_at TEXT NOT NULL |
| `partner_pending_orders` | Incoming partner orders waiting for acceptance. | id TEXT PK, provider TEXT NOT NULL, external_order_id TEXT NOT NULL, payload_json TEXT NOT NULL, unmapped_json TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'needs_mapping', created_at TEXT, released_at TEXT |
| `partner_push_queue` | Queue of order status pushes to partners. | id INTEGER PK, dedupe_key TEXT NOT NULL, provider TEXT NOT NULL, kind TEXT NOT NULL, payload_json TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 1, next_attempt_at INTEGER NOT NULL, last_error TEXT, created_at TEXT |
| `payment_idempotency` | Idempotency keys for payment submissions. | user_id TEXT NOT NULL PK, idempotency_key TEXT NOT NULL PK, bill_id TEXT NOT NULL, request_hash TEXT NOT NULL, response_json TEXT NOT NULL, created_at TEXT NOT NULL |
| `payment_method_merges` | History of payment method merge/rename operations. | id INTEGER PK, source_name TEXT NOT NULL, target_name TEXT NOT NULL, affected_payments INTEGER NOT NULL DEFAULT 0, merged_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `payment_methods` | Configured payment methods (type, label, active, sort). | id INTEGER PK, name TEXT NOT NULL, is_active INTEGER NOT NULL DEFAULT 1, sort_order INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `payment_transaction_ref_conflicts` | Conflicts when a transaction reference matches another payment. | method TEXT NOT NULL, transaction_id TEXT NOT NULL, bill_id TEXT NOT NULL, created_at TEXT NOT NULL, detected_at TEXT NOT NULL |
| `payment_transaction_refs` | Unique payment transaction references (dedupe fraud/duplicates). | method TEXT NOT NULL PK, transaction_id TEXT NOT NULL PK, bill_id TEXT NOT NULL, created_at TEXT NOT NULL |
| `print_logs` | History of print jobs and outcomes. | id INTEGER PK, bill_id INTEGER NOT NULL, user_id TEXT NOT NULL, printed_at TEXT DEFAULT CURRENT_TIMESTAMP, print_type TEXT DEFAULT 'receipt' |
| `printers` | Configured printers (transport, profile, target, roles). | id TEXT PK, name TEXT NOT NULL, connection_type TEXT NOT NULL, ip_address TEXT, port INTEGER DEFAULT 9100, is_default INTEGER DEFAULT 0, cash_drawer_pulse_enabled INTEGER NOT NULL DEFAULT 0, paper_width TEXT DEFAULT '80mm', text_size TEXT NOT NULL DEFAULT 'normal', profile_id TEXT DEFAULT NULL, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `product_image_versions` | Versions/cache keys of product images. | id TEXT PK, product_id TEXT NOT NULL, image_url TEXT NOT NULL, created_at TEXT NOT NULL |
| `product_variants` | Product variants (price, archived_at). | id TEXT PK, product_id TEXT NOT NULL, name TEXT NOT NULL, sku TEXT, barcode TEXT, price REAL NOT NULL, online_price REAL DEFAULT NULL, cost_price REAL DEFAULT NULL, track_inventory INTEGER DEFAULT 0, stock_quantity REAL DEFAULT 0, low_stock_threshold REAL DEFAULT NULL, inventory_product_id TEXT DEFAULT NULL, inventory_deduction_quantity REAL DEFAULT 1, is_active INTEGER DEFAULT 1, sort_order INTEGER DEFAULT 0, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, recipe_multiplier REAL NOT NULL DEFAULT 1, archived_at TEXT DEFAULT NULL |
| `products` | Menu products (price, category, tax fields, stock, image, deleted_at). | id TEXT PK, category_id TEXT, name TEXT NOT NULL, description TEXT, price REAL NOT NULL DEFAULT 0, cost REAL DEFAULT 0, sku TEXT, barcode TEXT, sale_unit TEXT NOT NULL DEFAULT 'each', allow_fractional_quantity INTEGER NOT NULL DEFAULT 0, weight_precision INTEGER NOT NULL DEFAULT 3, image_url TEXT, is_active INTEGER DEFAULT 1, sort_order INTEGER DEFAULT 0, track_inventory INTEGER DEFAULT 0, stock_quantity REAL DEFAULT 0, low_stock_threshold REAL DEFAULT 5, tax_type TEXT DEFAULT 'none', tax_rate REAL DEFAULT 0, tax_category_id TEXT DEFAULT NULL, tax_behavior TEXT DEFAULT 'country_default', cb_percent REAL DEFAULT 0, tags TEXT, inventory_product_id TEXT DEFAULT NULL, inventory_deduction_quantity REAL DEFAULT 1, deleted_at TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, dietary_tags TEXT DEFAULT NULL, requires_kitchen INTEGER NOT NULL DEFAULT 1, ai_generated_image INTEGER NOT NULL DEFAULT 0 |
| `recipe_items` | Recipe ingredient lines (product/variant/supply quantities). | id TEXT PK, recipe_id TEXT NOT NULL, supply_id TEXT NOT NULL, quantity REAL NOT NULL, unit TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `recipes` | Recipes attached to products/variants. | id TEXT PK, product_id TEXT NOT NULL, yield_quantity REAL NOT NULL DEFAULT 1, is_active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `refund_idempotency` | Idempotency keys for refunds. | user_id TEXT NOT NULL PK, idempotency_key TEXT NOT NULL PK, bill_id TEXT NOT NULL, request_hash TEXT NOT NULL, response_json TEXT NOT NULL, created_at TEXT NOT NULL |
| `refunds` | Refunds linked to bills/orders with items and reasons. | id INTEGER PK, bill_id INTEGER NOT NULL, order_item_id INTEGER, amount_cents INTEGER NOT NULL, method TEXT NOT NULL, reason TEXT, shift_id TEXT, approved_by TEXT NOT NULL, created_by TEXT NOT NULL, created_at TEXT NOT NULL, cash_session_id INTEGER |
| `retired_bill_numbers` | Bill numbers retired from reuse after reset/restore. | bill_number TEXT NOT NULL PK |
| `revoked_tokens` | Revoked JWT ids/tokens for logout/session invalidation. | token_hash TEXT PK, expires_at INTEGER NOT NULL, revoked_at TEXT NOT NULL |
| `role_permission_overrides` | Owner-configured role permission overrides. | role TEXT NOT NULL PK, permission_id TEXT NOT NULL PK, effect TEXT NOT NULL, updated_by TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `sequences` | Order/bill number sequence counters per name/date bucket. | name TEXT NOT NULL PK, date TEXT NOT NULL PK, current_value INTEGER NOT NULL DEFAULT 0 |
| `settings` | Key/value store for all app settings. | key TEXT PK, value TEXT, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `station_users` | Kitchen station to staff assignment. | user_id TEXT NOT NULL PK, station_id TEXT NOT NULL PK, created_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `store_diagnostics_outbox` | Outbox of store diagnostics bundles. | event_id TEXT PK, payload TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending', attempt_count INTEGER NOT NULL DEFAULT 0, next_attempt_at TEXT, last_error TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, delivered_at TEXT, transport TEXT NOT NULL DEFAULT 'signed', permanent_failure INTEGER NOT NULL DEFAULT 0 |
| `supplies` | Inventory supplies/ingredients (stock, cost, deleted_at). | id TEXT PK, name TEXT NOT NULL, base_unit TEXT NOT NULL, stock_quantity REAL NOT NULL DEFAULT 0, low_stock_threshold REAL, is_active INTEGER NOT NULL DEFAULT 1, deleted_at TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, unit_cost REAL DEFAULT NULL |
| `supply_movements` | Supply stock movement ledger. | id INTEGER PK, supply_id TEXT NOT NULL, quantity_delta REAL NOT NULL, movement_type TEXT NOT NULL, unit TEXT NOT NULL, stock_after REAL NOT NULL, reason TEXT, actor_user_id TEXT NOT NULL, reference_type TEXT, reference_id TEXT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, unit_cost REAL DEFAULT NULL, total_cost REAL DEFAULT NULL, unit_cost_after REAL DEFAULT NULL |
| `support_ticket_outbox` | Outbox of support tickets (with log tails). | client_ticket_id TEXT PK, payload TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending', support_code TEXT, attempt_count INTEGER NOT NULL DEFAULT 0, next_attempt_at TEXT, last_error TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, delivered_at TEXT |
| `table_assists` | Customer requests for waiter/bill from table QR. | id TEXT PK, request_id TEXT NOT NULL, kind TEXT NOT NULL, table_id TEXT, requested_at TEXT NOT NULL, resolved_at TEXT, resolved_by TEXT |
| `table_qr_codes` | QR tokens per table/counter for table ordering. | id TEXT PK, kind TEXT NOT NULL, table_id TEXT, token TEXT NOT NULL, enabled INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL, rotated_at TEXT |
| `tables` | Dining tables and counters (name, seats, area, active). | id TEXT PK, number TEXT NOT NULL, capacity INTEGER DEFAULT 4, status TEXT DEFAULT 'available', floor TEXT, section TEXT, position_x REAL, position_y REAL, kitchen_station_id TEXT, is_active INTEGER DEFAULT 1, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP, reservation_customer_id TEXT |
| `tax_categories` | Tax categories per tax pack version. | id TEXT PK, pack_version_id TEXT NOT NULL, category_id TEXT NOT NULL, label TEXT NOT NULL, default_behavior TEXT, definition_json TEXT NOT NULL, created_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `tax_config_audit` | Audit of tax configuration changes. | id INTEGER PK, action TEXT NOT NULL, pack_id TEXT, pack_version_id TEXT, override_id TEXT, actor_user_id TEXT, details_json TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `tax_overrides` | Merchant per-product tax category overrides. | id TEXT PK, pack_version_id TEXT NOT NULL, entity_type TEXT NOT NULL, entity_id TEXT, field_name TEXT NOT NULL, value_json TEXT NOT NULL, created_by_user_id TEXT, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `tax_rules` | Tax rules (percent/fixed, base rules, conditions) per pack version. | id TEXT PK, pack_version_id TEXT NOT NULL, rule_id TEXT NOT NULL, label TEXT NOT NULL, calculation_type TEXT NOT NULL, rate TEXT, amount TEXT, applies_per TEXT, base_rule_ids TEXT, definition_json TEXT NOT NULL, created_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `user_permission_overrides` | Per-user permission overrides. | user_id TEXT NOT NULL PK, permission_id TEXT NOT NULL PK, effect TEXT NOT NULL, updated_by TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP |
| `users` | Staff accounts (role, hashed PIN/password, active, station). | id TEXT PK, name TEXT NOT NULL, email TEXT, password TEXT NOT NULL, role TEXT NOT NULL DEFAULT 'cashier', pin TEXT, pin_hash TEXT, category_ids TEXT, is_active INTEGER DEFAULT 1, terms_accepted_at TEXT, tokens_valid_after TEXT DEFAULT NULL, station_assignments_configured INTEGER NOT NULL DEFAULT 0, created_at TEXT DEFAULT CURRENT_TIMESTAMP, updated_at TEXT DEFAULT CURRENT_TIMESTAMP |
| `webhook_deliveries` | Webhook delivery outbox and log. | id INTEGER PK, endpoint_id TEXT NOT NULL, event_id TEXT NOT NULL, event_type TEXT NOT NULL, payload_json TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending', attempts INTEGER NOT NULL DEFAULT 0, next_attempt_at TEXT, last_status_code INTEGER, last_error TEXT, created_at TEXT NOT NULL, delivered_at TEXT |
| `webhook_endpoints` | Webhook endpoints, event selections, encrypted signing secrets. | id TEXT PK, label TEXT NOT NULL, url TEXT NOT NULL, event_types TEXT NOT NULL, secret_encrypted TEXT, enabled INTEGER NOT NULL DEFAULT 0, api_key_id TEXT, cursor_seq INTEGER NOT NULL DEFAULT 0, created_by TEXT, created_at TEXT NOT NULL, updated_at TEXT NOT NULL |
| `whatsapp_blocklist` | WhatsApp numbers blocked from messaging. | phone_e164 TEXT PK, reason TEXT, blocked_at TEXT DEFAULT CURRENT_TIMESTAMP, blocked_by_user_id TEXT |
| `whatsapp_message_attempts` | Delivery attempts per outbound WhatsApp message. | id INTEGER PK, message_id INTEGER NOT NULL, external_message_id TEXT NOT NULL, created_at TEXT NOT NULL |
| `whatsapp_messages` | WhatsApp message log (direction, status, payload). | id INTEGER PK, bill_id INTEGER, customer_id TEXT, phone_e164 TEXT NOT NULL, direction TEXT NOT NULL, kind TEXT NOT NULL DEFAULT 'manual_reply', status TEXT NOT NULL DEFAULT 'queued', body TEXT NOT NULL, external_message_id TEXT, error TEXT, queued_at TEXT DEFAULT CURRENT_TIMESTAMP, seen_at TEXT, typing_at TEXT, sent_at TEXT, delivered_at TEXT, read_at TEXT, failed_at TEXT, created_by_user_id TEXT, cash_closure_id INTEGER |

Notes:
- FTS shadow tables (`*_fts_config`, `*_fts_data`, `*_fts_docsize`, `*_fts_idx`) are internal SQLite
  FTS5 storage for `customers_search_fts`, `orders_search_fts`, `audit_log_fts`.
- Timestamps are SQLite `CURRENT_TIMESTAMP` UTC text (`YYYY-MM-DD HH:MM:SS`) via `now()`.
- Archived/anonymized: products/categories/supplies use `deleted_at`; variants use `archived_at`;
  customers use `anonymized_at`; others use `is_active=0`.
- Numbering: `sequences` table with `name` and date/period bucket; `generateOrderNumber()`,
  `generateBillNumber()` in `main/db.ts`, formats `[prefix-][date-or-period-]NNNN`.

## 2. Backend surface

Moved to `contract-routes-1.md` (orders to reports) and `contract-routes-2.md` (settings, backup, integrations, WhatsApp, AI, IPC).

## 3. Screens (frontend/src/app)

Next.js App Router with static export (`output: 'export'`), 28 `page.tsx` files, 510 files under
`frontend/src`. Routes:

| Route | Feature group |
|---|---|
| `/` | Redirect/entry to POS/dashboard (auth-aware). |
| `/auth/login`, `/auth/recover`, `/auth/register` | Auth, password recovery, tenant selection. |
| `/setup` | First-run setup wizard (store, country, tax, owner account). |
| `/trust` | Secure Network local CA trust/help page for LAN devices. |
| `/pos` | Main POS sale screen: menu grid, cart, table/order type, checkout. |
| `/tables` | Floor plan, tables, counters, move/merge, QR. |
| `/orders` | Open orders, held orders, scheduled, awaiting payment, discounts. |
| `/products`, `/addon-groups` | Menu catalog, variants, add-ons, CSV import. |
| `/inventory` | Stock, movements, recipes, supplies, CSV import. |
| `/customers` | Customer list, profile, loyalty, drive-through. |
| `/dashboard` (+ `/dashboard/product-sales`) | Sales dashboard, top products, reports. |
| `/expenses` | Expense records and categories. |
| `/kds` | Kitchen display inside dashboard shell. |
| `/kds-standalone` | Standalone KDS page for `:3002` display/tablet (PWA manifest). |
| `/server-standalone` | Server App ordering page for `:3003` (PWA manifest). |
| `/customer-display` | Customer-facing display feed. |
| `/whatsapp` | WhatsApp connection, templates, message log. |
| `/channel-orders` | Incoming channel/partner orders inbox. |
| `/print-test` | Printer setup/test print page. |
| `/staff` | Staff accounts, roles, permissions, kitchen stations. |
| `/audit` | Audit log viewer. |
| `/support` | Support ticket, diagnostics, Store Doctor. |
| `/settings` | Large settings area (store, tax, printers, receipts, regional, integrations, AI, backup, updates, about). |
| `/order-history-demo` | Demo-mode order history showcase. |

Notable frontend areas: `components/pos` (CartPanel, PaymentModal, PrepaidCheckoutModal),
`components/orders`, `components/tables` (FloorplanEditor), `components/kds`, `components/ai`,
`components/settings` (TaxConfigurationPanel, PrintersSettingsTab, ...), `frontend/src/lib/printer`
(WebUSB `PrinterService`, HTML print fallback), `frontend/src/lib/i18n` translations,
`store/` Zustand, `hooks/`.

## 4. Native pieces

**Printing (`main/printers/`, `shared/print/`, `frontend/src/lib/printer/`)**
- Document model: pure kernel `shared/print/**` (`PrintDocument` v1, `KotDocument` v1,
  `DeliverySlipDocument` v1, builders `buildBillDocument`/`buildKotDocument`/
  `buildDeliverySlipDocument`).
- Renderers: `document-classic.ts`, `document-compact.ts`, `document-kot.ts`,
  `document-delivery-slip.ts`, `document-merchant.ts`, compliance line template in `thermal.ts`,
  browser HTML `frontend/src/lib/printer/web-print.ts` and `kot-web-print.ts`, WebUSB
  `frontend/src/lib/printer/PrinterService.ts` (`navigator.usb`).
- Transports in `main/printers/thermal.ts` and helpers:
  - Network raw socket `:9100` via `printViaNetwork()` (4096-byte chunks + 10 ms delay, `DLE EOT`
    drain, target validation in `network-target.ts`, single-connection mutex in
    `network-port-lock.ts`).
  - Linux/macOS desktop CUPS: `lp -d <printer> -o raw -- <tmpfile>` (temp file `wx`, 0600).
  - Windows: `printViaUSBWindows()` spawns `powershell.exe` with an inline C# `Add-Type` P/Invoke
    into `winspool.drv` (`OpenPrinterW`/`StartDocPrinterW`/`WritePrinter`, RAW datatype); queue
    status pre-checks and optional `windows-queue-bypass.ts` raw TCP fallback.
  - macOS Mac App Store: IPP over `/private/var/run/cupsd` (`ipp-client.ts`,
    `application/vnd.cups-raw`).
  - WebUSB: browser API, requires secure origin (Secure Network HTTPS for LAN terminals).
- Status/discovery: `escpos-status.ts` (`DLE EOT` decode), `lan-discovery.ts` (port 9100 scan of
  private /24s + mDNS `_pdl-datastream._tcp`, `_ipp._tcp`, `_printer._tcp`), OS printer enumeration
  (`get-printers` IPC / `thermal.ts`), `capability-db.ts` + `escpos-printer-db.json`,
  `profiles.ts`, raster path (`raster-renderer.ts`, `raster-output.ts`, `raster-preload.ts`),
  `print-job-log.ts`.
- ESC/POS encoding: `@point-of-sale/codepage-encoder`, code pages per profile, text sizes, width
  measured by grapheme/display cells in `shared/print/width.ts`. Receipt oracle test:
  `tests/receipt-column-oracle.test.ts`.
- Cash drawer: ESC/POS pulse `ESC p 0 0x19 0xFA`, emitted only when `cash_drawer_pulse_enabled` is
  on and payment methods match `cash_drawer_pulse_methods` (fallback `cash`, `card`).
- Demo mode virtual printer: `main/demo/virtual-printer.ts`.

**LAN sync / multi-terminal**
- No peer-to-peer sync: one main process owns SQLite and serves HTTP/WebSocket to LAN clients.
- KDS WebSocket (`ws` `WebSocketServer`) at `/kds` on `:3001` and `:3002`, handler
  `setupKdsWebSocket` in `main/services/kds.ts`; full snapshots and broadcast grouping.
- Service discovery: `bonjour-service` in `main/index.ts` publishes mDNS service `Flo` of type
  `http` on host `flo` (TXT record with version, KDS/Server App ports and paths, HTTPS ports and
  CA SHA-256 when Secure Network is on).
- Secure Network: in-process HTTPS fronts per surface (`main/security/lan-tls/`), local root CA in
  `userData/secure-network/` encrypted with Electron `safeStorage`, `https-front.ts`,
  `windows-firewall.ts` (PowerShell firewall rule), certificate trust page `/trust`.
- Server App on `:3003` is a filtered proxy to `:3001`; KDS server on `:3002` reads the same DB.
- Cloud sync/backup: `main/services/cloud-sync.ts`, `cloud-backup.ts`, `google-drive.ts`,
  `dropbox.ts`; outbox table `cloud_sync_outbox`.
- Ordering gateway/partner hub: `main/routes/gateway.ts`, `connect.ts`, `partners.ts`,
  `channel-orders.ts`, `shared/gateway-protocol.ts`, `shared/connect-protocol.ts`,
  `shared/partners/`, `gateway/` deployment.

**Auto-update**: `electron-updater` in `main/index.ts` (`autoUpdater`, `checkForUpdates`,
`downloadUpdate`, `quitAndInstall`), channel/beta logic in `main/update-channel.ts`,
state/error classification in `main/update-state.ts`, IPC in `main/update-ipc.ts`.
`autoDownload=false`, `autoInstallOnAppQuit=false`; explicit user actions. Packaging in
`package.json`/`build/` (electron-builder targets: NSIS Windows, AppImage/deb Linux, dmg/mas macOS).

**Backup / restore**
- `main/db.ts`: `createBackup()`, `restoreBackup()`, `listBackups()`, `listBackupsPage()`,
  `discoverDowngradeBackupsAsync()`, `restoreCompatibleBackupForDowngrade()`; maintenance lock
  `withDatabaseMaintenanceLock()`; replacement journal for durable swap; retain 3 pre-restore safety
  copies.
- Daily local backup: `main/services/local-backup.ts`, writes to `Documents/FloCafe/Backups`,
  retention 5, startup/shutdown snapshots.
- Cloud backup: Google Drive (`@googleapis/drive`), Dropbox; restore via `cloud-backup.ts`.
- IPC `backup-database` / `restore-backup`; HTTP `POST /api/db/restore`, `/api/auth/setup/restore`.

**OS-specific code**
- `main/printers/thermal.ts` (Windows winspool PowerShell, CUPS `lp`, IPP MAS fallback),
  `main/printers/ipp-client.ts`, `windows-queue-bypass.ts`, `usb-device-permissions.ts`
  (Linux udev / WebUSB permissions), `main/security/lan-tls/windows-firewall.ts`,
  `main/title-bar-theme.ts` / `window-options.ts` (platform title bars), `main/csp.ts`,
  `main/lib/path-containment.ts`, `main/downgrade-recovery.ts` (shell open folder, releases URL),
  `main/services/html-to-pdf.ts` (hidden BrowserWindow PDF), Electron `safeStorage` for secrets,
  `main/services/customer-display-tokens.ts` / `kds pairing tokens` (`kds_pairing_tokens`),
  `main/services/master-pin.ts` (Master PIN authorization for money/destructive IPC actions).

## 5. Money and tax (must match to the cent)

All money math is backend-authoritative and uses `decimal.js` with
`Decimal.clone({ precision: 40, rounding: Decimal.ROUND_HALF_UP })`.

### Line items and item discounts (`main/routes/orders.ts`)

- Item pricing (POST `/api/orders`, POST `/api/orders/:id/items`, around lines 1222-1272 and
  2625-2732):
  - `itemSubtotal = unitPrice * quantity`
  - add-ons: `itemSubtotal += (addon.price || 0) * addonQty * quantity`
  - item discount: `itemSubtotal = Math.max(0, itemSubtotal - itemDiscount)`
  - tax: `calculateItemTax(tenantInfo, product, itemSubtotal, customer)` (in `main/services/tax.ts`)
  - item total: `itemSubtotal + (taxResult.tax_type === 'inclusive' ? 0 : taxResult.tax_amount)`
- Price override helper: `normalizeOverridePrice` in `main/services/item-price-override.ts`.
- Variant unit price: `resolveOrderItemVariant` / `variantUnitPrice` in
  `main/services/product-variants.ts`.

### Order-level discount (`main/routes/orders.ts`)

`resolveOrderLevelDiscountAmount(order, subtotal, decimals): number` (not exported, around line
1364):
- `subtotal <= 0` → `0`.
- `discount_type === 'percentage'` with `discount_value > 0` →
  `Math.min(subtotal, Number(((subtotal * discount_value) / 100).toFixed(decimals)))`.
- `percentage` without configured value, with existing `discount_amount > 0` → scale by new
  subtotal: `Math.min(subtotal, Number((existingDiscountAmount * (subtotal / previousSubtotal)).toFixed(decimals)))`.
- otherwise flat amount: `Math.min(subtotal, Number(flatDiscount.toFixed(decimals)))`.
- `decimals` comes from `getCurrencyFractionDigits(currency)` (`main/countries.ts`).

### Configured charges (`shared/charges.ts`, `main/services/charges.ts`)

- `calculateAppliedCharges(input: CalculateAppliedChargesInput): AppliedCharge[]`
  (`shared/charges.ts` line 279). Works in integer minor units (`Math.pow(10, decimals)`).
  - basis: `gross` = subtotal, `net` = subtotal - discount (`max(0, ...)`).
  - percentage: `percentageMinorUnits(basisMinor, value)` uses `BigInt`, rounds half up:
    `(basis * numerator + divisor/2) / divisor`.
  - fixed: `Math.max(0, toMinorUnits(value, factor))`.
  - waived optional charge records `amount: 0, waived: true`.
- `toStandardChargeColumns(charges, decimals)` maps `service_charge`, `packaging_charge`, and sums
  the rest into `other_charges`.
- `main/services/charges.ts`: `getChargeDefinitions()`, `resolveOrderCharges()`,
  `buildAppliedCharges()` read `custom_charges` setting.
- Activation/toggles: `chargeIdsAfterToggle()`.

### Tax computation (`main/services/tax-engine.ts`)

- `TaxEngine.calculate(input: TaxEngineInput): TaxCalculation`
- Types: `TaxEngineInput` (pack, currency, country, jurisdiction, businessType, storeStateCode,
  transactionDate, customer, lines), `TaxEngineLine` (lineId, kind, quantity, unitPrice, discount,
  taxBehavior, transactionCategoryId, transactionExempt, merchantCategoryId, taxCategoryId,
  productCategoryId, parentProductCategoryId, inheritParentCategory).
- Line math (`calculateRawLine`):
  - `grossAmount = unitPrice * quantity`; clamp discount: `gross = max(0, grossAmount - discount)`.
  - category resolution order (`resolveTaxCategory`): transaction exemption → transaction override →
    merchant override → explicit `taxCategoryId`/`productCategoryId` → parent (addons) →
    pack `defaultCategories[kind]` → `unclassifiedCategoryId`.
  - behavior: explicit or category default, else `inclusivePricingDefault ? 'inclusive' : 'exclusive'`.
  - inclusive percent taxes solved as linear system:
    `taxableBase = (gross - fixedTotal - interceptTotal) / (1 + coefficientTotal)`;
    supports compound rules via `baseRuleIds`; fixed inclusive tax > gross throws.
  - exclusive percent taxes applied on `taxableBase` plus line-local dependency amounts; fixed
    rules `per unit` or `per line`.
- Rounding (`roundPlaces`, `ROUNDING` map: half_up, half_even, floor, ceiling; `roundIncrement`):
  - `taxRounding.scope`: `unit` (round per-unit then multiply qty), `line` (round each component per
    line), `document` (floor all to `quantum = 10^-places`, then distribute `target - floorSum` in
    `quantum` steps sorted by largest remainder, tie by ruleId then lineId).
  - decimal places: currency fraction digits when currency supplied, else
    `pack.taxRounding.decimalPlaces`.
  - `payableTotal = roundIncrement(totalBeforePayableRounding, increment, payableRounding.method)`,
    where `roundIncrement(v, inc, method) = v.div(inc).toDecimalPlaces(0, method).mul(inc)`.
  - `canonical(Decimal)` trims trailing zeros; `applyPayableRounding(exactTotal: number,
    pack: CountryPack, currency?: string): { total: number; adjustment: number }` rounds the exact
    total to currency places HALF_UP then to the payable increment.
- Snapshots: `snapshot = { packId, packVersion, effectiveFrom, taxRounding, payableRounding,
  appliedRuleIds, lines }`, stored as JSON in `order_items.tax_snapshot` / `orders.tax_snapshot`.

### Document tax, discount scaling and rollup (`main/services/tax.ts`)

- `computeDiscountTaxRatio(discountedSubtotal: Decimal.Value, subtotal: Decimal.Value): Decimal`
  returns `clamp(discountedSubtotal, 0, subtotal) / subtotal`, or `1` if subtotal <= 0.
- `calculateDocumentTaxes(tenant: TenantInfo, input: DocumentTaxCalculationInput):
  DocumentTaxResult` evaluates all item lines plus configured charge lines
  (`service_charge`, `packaging_charge`, `delivery_charge`) in one engine call so document-scope
  remainder allocation sees them together.
- `calculateDocumentItemTaxes(...)`, `calculateItemTax(tenant, product, taxableAmount, customer,
  packOverride?)`, `calculateConfiguredChargeTaxes(...)`.
- `aggregateTaxBreakdown(itemBreakdowns, minorFactor = 100)` keys by `title_rate`, sums with
  `round(x, 4)` then rounds to `log10(minorFactor)` decimals; local `round()` uses
  `Math.round(Number(value + 'e' + decimals))` string trick.
- `allocateDocumentTaxRounding(args)` and `rollupOrderTaxes(args)` in `main/services/tax.ts`
  rescale item tax by ratio and reallocate the document remainder; `combineItemAndChargeTaxes()`.
- `scaleTaxBreakdowns`, `scaleTaxSnapshots`, `invertTaxSnapshot`, `invertTaxBreakdown` support
  refunds and splits.
- `calculateTaxPreview(req, res)` (route `POST /api/tax/preview`, line 1445).
- Pack lookup: `getActiveCountryPack(country)` reads `country_packs`/`country_pack_versions`, falls
  back to bundled JSON in `main/tax-packs/`; rules and categories are data (`main/tax-packs/types.ts`).

### Order totals (`main/services/orders.ts`)

- `calculateOrderTotals(db, orderId): OrderTotals` sums active (non-terminal) `order_items`:
  `subtotal` = sum `item.subtotal`, `totalTax` = sum `item.tax_amount`, `exclusiveTax` = sum of
  items whose `tax_type !== 'inclusive'`, collects breakdowns/snapshots.
- `recomputeOrderTotals(input: RecomputeOrderTotalsInput): RecomputedOrderTotals`:
  - `effectiveDiscount = clamp(discountAmount, 0, subtotal)`; `discountedSubtotal = max(0, subtotal - effectiveDiscount)`.
  - if taxes enabled: compute charge taxes, allocate document rounding across items and charges,
    persist updated item tax/snapshot/total.
  - `taxRatio = computeDiscountTaxRatio(discountedSubtotal, subtotal)` when scaling applies
    (`when-discounted` only if discount > 0; `always` at bill discount site), else 1.
  - rollup item taxes and charge taxes (`rollupOrderTaxes`).
  - `preRoundTotal = discountedSubtotal + taxRollup.exclusiveTaxAmount + delivery_charge +
    packaging_charge + service_charge + other_charges`.
  - `total = preRoundTotal.toDecimalPlaces(decimals, Decimal.ROUND_HALF_UP).toNumber()`; throws if
    total exceeds safe integer minor units.

### Bills, payments, rounding to settlement (`main/routes/bills.ts`)

- `POST /api/bills/generate` and `createOrSyncBillForOrder(db, orderId)`:
  copy order subtotal, tax, discount, charges, charges_breakdown, and compute payable rounding:
  `const { total, adjustment: roundOff } = applyPayableRounding(order.total || 0, pack, currency);`
  Insert bill with `round_off = roundOff`, `total`, `paid_amount = 0`, `balance = total`,
  `payment_status = 'unpaid'`.
- Payments (`POST /api/bills/:id/payments` and related): compare in minor units
  `Math.round(amount * minorFactor)`; reject overpayment
  (`payment_exceeds_balance`, `non_cash_exceeds_balance`); update `paid_amount`, `balance =
  max(0, total - paid_amount)`, set `payment_status='paid'` and `balance=0` when settled.
  Idempotency via `payment_idempotency`, duplicate reference check via
  `payment_transaction_refs` / conflicts table.
- Split buckets/items use `allocateMinorUnits()` and `composeSplitTotals()` in `main/routes/bills.ts`.
- Refunds: `main/services/refund.ts` + `main/routes/refunds.ts`; `refunds` and
  `refund_idempotency`; manager approval windows `REFUND_MANAGER_WINDOWS`.

**Rounding summary a rewrite must match**
- Tax: `Decimal` precision 40, HALF_UP default; pack-configured method per `taxRounding`; per-unit,
  per-line, or document largest-remainder distribution by 10^-places quantum.
- Payable total: round exact total to currency decimals HALF_UP, then snap to
  `payableRounding.increment` with configured method; difference stored in `round_off`.
- Charges: integer minor units with BigInt half-up percentage.
- Discounts: percentage/flat via JS `toFixed(decimals)` then `Math.min(subtotal, ...)`; tax ratio
  applied to item tax with HALF_UP at currency decimals.
- Order total pre-payable rounding: Decimal sum then `toDecimalPlaces(decimals, ROUND_HALF_UP)`.

## 6. Size (scc)

Tool: `scc` v3.7.0 (`go install github.com/boyter/scc/v3@latest`), run from `FLOCAFE_DIR` over
`main shared gateway frontend/src`. Raw files: `docs/data/scc-summary.csv` (by language),
`docs/data/scc-all-by-file.csv` (per file), `docs/data/scc-by-feature.txt` (feature group totals),
`docs/data/scc-files-by-group-{1,2}.tsv` (group per path), `docs/data/scc-by-area.txt`.

Language totals (all scanned files, including JSON/Markdown/CSS):
TypeScript 351,037 lines / 323,192 code across 1,015 files (the 1,115-file figure in
`scc-all-by-file.csv` is the Python-filtered TS/JS set used for feature groups: 1,022 files,
324,625 code); JSON 190,376 lines (86 files, mostly locales and `escpos-printer-db.json`); CSS
1,743; JavaScript 1,126; Markdown 250.

By area (TS/JS code lines): `main` 174,153, `frontend/src` 133,349, `shared` 13,596, `gateway`
3,527.

By feature group (TS/JS code lines; full table in `docs/data/scc-by-feature.txt`):

| Rank | Feature group | Files | Code | Lines |
|---|---|---|---|---|
| 1 | Settings, i18n, Shell & UI | 305 | 78,814 | 85,137 |
| 2 | Orders, Bills, Payments, Cash | 107 | 53,372 | 56,937 |
| 3 | Printing | 85 | 36,908 | 40,504 |
| 4 | Backup, DB, Diagnostics, Support & Recovery | 71 | 31,616 | 34,193 |
| 5 | AI & MCP | 176 | 28,921 | 31,506 |
| 6 | Integrations, LAN, Sync, Gateway, Partners | 78 | 24,999 | 27,361 |
| 7 | Menu, Products, Inventory, Supplies, Recipes | 39 | 14,064 | 15,293 |
| 8 | Reports, Audit, Analytics | 33 | 12,715 | 13,985 |
| 9 | Tax | 13 | 8,640 | 9,377 |
| 10 | WhatsApp | 9 | 7,828 | 8,394 |
| 11 | KDS & Kitchen | 28 | 7,406 | 8,100 |
| 12 | Desktop Shell, IPC, Servers & Updates | 29 | 6,202 | 7,133 |
| 13 | Auth, Security, Staff & Permissions | 18 | 6,052 | 6,892 |
| 14 | Tables, Floor, QR, Drive-through | 13 | 4,429 | 4,847 |
| 15 | Customers & Loyalty | 10 | 1,682 | 1,868 |
| 16 | Demo mode | 8 | 977 | 1,113 |
| | **Total** | **1,022** | **324,625** | **352,640** |

Mapping rules (path to group) are in the script record above and in
`docs/data/scc-files-by-group-{1,2}.tsv`; groups overlap with the route groups but use the same feature
names. Largest single files: `main/db.ts` 12,058 code, `main/routes/orders.ts` 7,513,
`main/routes/bills.ts` 6,027, `main/printers/thermal.ts` 5,314,
`main/print/print-labels.generated.ts` 5,231.

## Not checked / limits

- No Windows or macOS runtime here; platform-specific printing, firewall, and packaging claims come
  from source and `docs/architecture/printing.md`, not from running them.
- Route count is from source regex (`router.<method>(` with string literal path), 528 routes; one
  dynamic route in `bills.ts` is included by manual inspection. `docs/reference/api.md` is the
  authority for per-route permissions and parameters.
- Schema was dumped by running `initDatabase()` on an empty temp `userData` with the source tree at
  c71c7e10; this is the ideal schema, not a migrated historical `flo.db`.
- scc feature mapping is heuristic by path; some shared helpers may belong to more than one group.
