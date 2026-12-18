# Spec: Product variants and add-ons at the POS (V1)

## Objective
A cashier sells a product with a variant (for example a size) and add-ons (for
example an extra shot) as FloCafe does. Price, tax, bill, receipt and kitchen
ticket match FloCafe. Read and sell only: no add-on group management screens.
Products CRUD stays as it is.

## Commands
- Copy DB: `sh app/scripts/copy-db.sh`
- Go tests: `cd app && CGO_ENABLED=0 go test -count=1 ./...`
- TSX tests: `cd app && CGO_ENABLED=0 go tool nsgo test`
- Goldens: run the `app/scripts/golden-*-from-flocafe.ts` scripts from
  `FLOCAFE_DIR` with `APP_DIR=<repo>/app`.

## Project Structure
- `app/catalog/addons.go`: read add-on groups and variants of a product, and
  validate a variant plus add-on selection.
- `app/pos`: quote and order creation store the variant and add-ons; receipts
  and KOT print them.
- `app/screens/Pos.tsx` and `app/screens/ProductOptionsSheet.tsx`: one sheet
  for products with variants or add-ons; a plain product still adds in one tap.
- `app/scripts/golden-addons-from-flocafe.ts`, `app/testdata/golden-addons.json`:
  FloCafe's own order route is the oracle.

## Code Style
Pure Go (`CGO_ENABLED=0`), house SQL in package files, errors in FloCafe's
wording, money math through `app/money`.

## Testing Strategy
- New Go test files under `app/catalog` and `app/pos` on `testdb.Copy`.
- Golden totals for at least 5 cases from FloCafe's own code: variant only,
  add-ons only, both, a priced add-on with tax, quantity 2+.
- Byte-equal receipt and KOT goldens extended with variant and add-ons.
- TSX tests in a new file for the sheet and the one-tap plain product.

## Boundaries
- Always: match FloCafe's rules with file:line citations; keep files under
  1000 lines; `gofmt` clean.
- Ask first: schema changes (none: use FloCafe's columns and tables).
- Never: edit `app/expenses`, `app/catalog/categories`, `app/customers`; push
  or merge; edit `FLOCAFE_DIR`.

## Success Criteria
- Reading a product returns its active variants and active add-on groups linked
  to the product or its category, with min/max/required rules.
- Selection validation matches FloCafe's refusals for variant, add-on
  availability, quantity limits, group maximum and required minimum.
- Order creation writes `order_items.variant_id` (when the column exists),
  `order_items.variant_selection` and `order_item_addons` rows; totals and tax
  match FloCafe goldens.
- Receipt and KOT bytes match FloCafe's renderer goldens.
- POS opens one sheet for products with options; plain products add in one tap.

## Out of Scope (Deferred)
- Add-on group create/edit screens: management is not in this slice.
- Online platform price for variants: the MVP sells in store only.
- Add-on tax behavior and tax category overrides: FloCafe order creation taxes
  the line subtotal with the parent product (`main/routes/orders.ts:1246`).

## Open Questions
None.
