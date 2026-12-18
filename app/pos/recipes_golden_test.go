package pos

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"app/inventory"
	"app/refunds"
	"app/store"
)

type recipeGoldenMovement struct {
	SupplyID      string  `json:"supplyId"`
	QuantityDelta float64 `json:"quantityDelta"`
	MovementType  string  `json:"movementType"`
	Reason        string  `json:"reason"`
	ReferenceType string  `json:"referenceType"`
	ReferenceKind string  `json:"referenceKind"`
	Unit          string  `json:"unit"`
	StockAfter    float64 `json:"stockAfter"`
}

type recipeGoldenState struct {
	Stocks    map[string]float64     `json:"stocks"`
	Movements []recipeGoldenMovement `json:"movements"`
}

type recipeGoldenSnapshot struct {
	ItemID              int64              `json:"itemId"`
	ProductID           string             `json:"productId"`
	YieldQuantity       float64            `json:"yieldQuantity"`
	CostKnown           bool               `json:"costKnown"`
	TotalIngredientCost *float64           `json:"totalIngredientCost"`
	IngredientCost      *float64           `json:"ingredientCost"`
	IngredientCostKnown int                `json:"ingredientCostKnown"`
	Components          map[string]float64 `json:"components"`
	ComponentCosts      map[string]struct {
		UnitCost *float64 `json:"unitCost"`
		LineCost *float64 `json:"lineCost"`
	} `json:"componentCosts"`
}

type recipeGoldenFile struct {
	Validation []struct {
		Name    string  `json:"name"`
		Message *string `json:"message"`
	} `json:"validation"`
	Supplies []struct {
		ID       string  `json:"id"`
		Name     string  `json:"name"`
		BaseUnit string  `json:"baseUnit"`
		Stock    float64 `json:"stock"`
		UnitCost float64 `json:"unitCost"`
	} `json:"supplies"`
	Recipes []struct {
		ProductID     string  `json:"productId"`
		YieldQuantity float64 `json:"yieldQuantity"`
		Items         []struct {
			SupplyID string  `json:"supply_id"`
			Quantity float64 `json:"quantity"`
			Unit     string  `json:"unit"`
		} `json:"items"`
	} `json:"recipes"`
	Variants []struct {
		ID               string  `json:"id"`
		ProductID        string  `json:"productId"`
		Name             string  `json:"name"`
		Price            float64 `json:"price"`
		RecipeMultiplier float64 `json:"recipeMultiplier"`
	} `json:"variants"`
	Expected struct {
		AfterSale struct {
			recipeGoldenState
			Snapshots []recipeGoldenSnapshot `json:"snapshots"`
		} `json:"afterSale"`
		AfterCancel recipeGoldenState `json:"afterCancel"`
		VoidSale    recipeGoldenState `json:"voidSale"`
		AfterVoid   recipeGoldenState `json:"afterVoid"`
		RefundSale  recipeGoldenState `json:"refundSale"`
		AfterRefund recipeGoldenState `json:"afterRefund"`
	} `json:"expected"`
}

func loadRecipeGolden(t *testing.T) recipeGoldenFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-recipes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var g recipeGoldenFile
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func setupRecipeGoldenDB(t *testing.T, g recipeGoldenFile) *sql.DB {
	t.Helper()
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ensureAddonFixtureTables(t, db)
	if err := inventory.EnsureSchema(db); err != nil {
		t.Fatal(err)
	}
	for table, cols := range map[string]map[string]string{
		"order_items": {
			"recipe_snapshot":       "TEXT DEFAULT NULL",
			"inventory_product_id":  "TEXT DEFAULT NULL",
			"inventory_variant_id":  "TEXT DEFAULT NULL",
			"requires_kitchen":      "INTEGER DEFAULT 0",
			"ingredient_cost":       "REAL DEFAULT NULL",
			"ingredient_cost_known": "INTEGER NOT NULL DEFAULT 0",
		},
		"order_item_addons": {"inventory_deducted_quantity": "REAL NOT NULL DEFAULT 0"},
	} {
		have, err := store.ColumnSet(db, table)
		if err != nil {
			t.Fatal(err)
		}
		for col, def := range cols {
			if !have[col] {
				if _, err := db.Exec("ALTER TABLE " + table + " ADD COLUMN " + col + " " + def); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	for _, stmt := range []string{`DELETE FROM recipe_items`, `DELETE FROM recipes`, `DELETE FROM supplies`} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range g.Supplies {
		if _, err := db.Exec(`INSERT INTO supplies (id, name, base_unit, stock_quantity, unit_cost, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 1, datetime('now'), datetime('now'))`, s.ID, s.Name, s.BaseUnit, s.Stock, s.UnitCost); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []struct{ id, name string }{{"prod-g-latte", "Latte"}, {"prod-g-mocha", "Mocha"}} {
		if _, err := db.Exec(`DELETE FROM products WHERE id = ?`, p.id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO products (id, category_id, name, description, price, sku, is_active,
			sort_order, track_inventory, stock_quantity, tax_type, tax_rate, tax_behavior, created_at, updated_at)
			SELECT ?, (SELECT id FROM categories WHERE deleted_at IS NULL ORDER BY sort_order, id LIMIT 1),
			?, '', 100, '', 1, 1, 0, 0, 'none', 0, 'country_default', datetime('now'), datetime('now')`,
			p.id, p.name); err != nil {
			t.Fatal(err)
		}
	}
	for _, v := range g.Variants {
		if _, err := db.Exec(`DELETE FROM product_variants WHERE id = ?`, v.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO product_variants (id, product_id, name, sku, price, track_inventory,
			stock_quantity, recipe_multiplier, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, '', ?, 0, 0, ?, 1, 1, datetime('now'), datetime('now'))`,
			v.ID, v.ProductID, v.Name, v.Price, v.RecipeMultiplier); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func recipeStocks(t *testing.T, db *sql.DB, g recipeGoldenFile) map[string]float64 {
	t.Helper()
	out := map[string]float64{}
	for _, s := range g.Supplies {
		out[s.ID] = stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = ?`, s.ID)
	}
	return out
}

func recipeMaxMovementID(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM supply_movements`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func recipeMovementsSince(t *testing.T, db *sql.DB, sinceID int64, itemIDs []int64) []recipeGoldenMovement {
	t.Helper()
	rows, err := db.Query(`SELECT supply_id, quantity_delta, movement_type, COALESCE(reason, ''),
		COALESCE(reference_type, ''), COALESCE(reference_id, ''), unit, stock_after
		FROM supply_movements WHERE id > ? ORDER BY id`, sinceID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []recipeGoldenMovement{}
	for rows.Next() {
		var m recipeGoldenMovement
		var refID string
		if err := rows.Scan(&m.SupplyID, &m.QuantityDelta, &m.MovementType, &m.Reason,
			&m.ReferenceType, &refID, &m.Unit, &m.StockAfter); err != nil {
			t.Fatal(err)
		}
		m.ReferenceKind = refID
		for _, id := range itemIDs {
			if refID == itoa64(id) {
				m.ReferenceKind = "item"
			} else if len(refID) > len(itoa64(id)) && refID[:len(itoa64(id))+1] == itoa64(id)+":" {
				m.ReferenceKind = "item:timestamp"
			}
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	sortGoldenMovements(out)
	return out
}

func sortGoldenMovements(m []recipeGoldenMovement) {
	sort.Slice(m, func(i, j int) bool {
		a, b := m[i], m[j]
		if a.SupplyID != b.SupplyID {
			return a.SupplyID < b.SupplyID
		}
		if a.MovementType != b.MovementType {
			return a.MovementType < b.MovementType
		}
		if a.StockAfter != b.StockAfter {
			return a.StockAfter < b.StockAfter
		}
		return a.QuantityDelta < b.QuantityDelta
	})
}

func assertRecipeState(t *testing.T, label string, db *sql.DB, g recipeGoldenFile, itemIDs []int64,
	sinceID int64, wantStocks map[string]float64, wantMovements []recipeGoldenMovement) {
	t.Helper()
	if got := recipeStocks(t, db, g); !reflect.DeepEqual(got, wantStocks) {
		t.Fatalf("%s: supply stocks = %v, want %v", label, got, wantStocks)
	}
	got := recipeMovementsSince(t, db, sinceID, itemIDs)
	want := append([]recipeGoldenMovement{}, wantMovements...)
	sortGoldenMovements(want)
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		gotJSON, _ := json.MarshalIndent(got, "", " ")
		wantJSON, _ := json.MarshalIndent(want, "", " ")
		t.Fatalf("%s: supply_movements =\n%s\nwant\n%s", label, gotJSON, wantJSON)
	}
}

func orderItemIDs(t *testing.T, db *sql.DB, orderID int64) []int64 {
	t.Helper()
	rows, err := db.Query(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

func recipeItemInput(productID string, quantity int, variantID string) OrderItemInput {
	return OrderItemInput{
		ProductID: productID, ProductName: productID, UnitPrice: 100, Quantity: quantity,
		Subtotal: float64(100 * quantity), Total: float64(100 * quantity), VariantID: variantID,
		TaxBreakdownJSON: "[]", TaxType: "none",
	}
}

func createRecipeGoldenOrder(t *testing.T, items []OrderItemInput) (OrderCreated, error) {
	subtotal := 0.0
	for _, it := range items {
		subtotal += it.Total
	}
	return CreateOrder(CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "takeaway", Subtotal: subtotal, Total: subtotal,
		PayableTotal: subtotal, Items: items,
	})
}

func TestRecipeGoldenMatchesFloCafe(t *testing.T) {
	g := loadRecipeGolden(t)
	db := setupRecipeGoldenDB(t, g)
	owner := gapOwnerID(t, store.DBPath())

	// Recipe save errors match FloCafe's messages.
	for _, c := range g.Validation {
		if c.Message == nil {
			continue
		}
		var in inventory.RecipeInput
		item := func(supplyID string, qty float64, unit string) []inventory.RecipeItemInput {
			return []inventory.RecipeItemInput{{SupplyID: supplyID, Quantity: qty, Unit: unit}}
		}
		switch c.Name {
		case "product_missing":
			in = inventory.RecipeInput{Items: item("sup-g-beans", 18, "g")}
		case "product_unknown":
			in = inventory.RecipeInput{ProductID: "prod-nope", Items: item("sup-g-beans", 18, "g")}
		case "items_missing":
			in = inventory.RecipeInput{ProductID: "prod-g-latte"}
		case "supply_id_missing":
			in = inventory.RecipeInput{ProductID: "prod-g-latte", Items: item("", 18, "g")}
		case "duplicate_supply":
			in = inventory.RecipeInput{ProductID: "prod-g-latte", Items: []inventory.RecipeItemInput{
				{SupplyID: "sup-g-beans", Quantity: 18, Unit: "g"}, {SupplyID: "sup-g-beans", Quantity: 2, Unit: "g"}}}
		case "supply_missing":
			in = inventory.RecipeInput{ProductID: "prod-g-latte", Items: item("sup-nope", 1, "g")}
		case "quantity_zero":
			in = inventory.RecipeInput{ProductID: "prod-g-latte", Items: item("sup-g-beans", 0, "g")}
		case "unit_invalid":
			in = inventory.RecipeInput{ProductID: "prod-g-latte", Items: item("sup-g-beans", 1, "cup")}
		case "dimension_mismatch":
			in = inventory.RecipeInput{ProductID: "prod-g-latte", Items: item("sup-g-beans", 1, "ml")}
		case "yield_zero":
			zero := 0.0
			in = inventory.RecipeInput{ProductID: "prod-g-latte", YieldQuantity: &zero, Items: item("sup-g-beans", 18, "g")}
		default:
			t.Fatalf("unknown validation case %q", c.Name)
		}
		_, err := inventory.SaveRecipe(in)
		if err == nil || err.Error() != *c.Message {
			t.Fatalf("recipe save %s: error = %v, want %q", c.Name, err, *c.Message)
		}
	}

	for _, r := range g.Recipes {
		items := make([]inventory.RecipeItemInput, 0, len(r.Items))
		for _, it := range r.Items {
			items = append(items, inventory.RecipeItemInput{SupplyID: it.SupplyID, Quantity: it.Quantity, Unit: it.Unit})
		}
		if _, err := inventory.SaveRecipe(inventory.RecipeInput{
			ProductID: r.ProductID, YieldQuantity: &r.YieldQuantity, Items: items,
		}); err != nil {
			t.Fatal(err)
		}
	}

	// 1. Sale and pending item cancel.
	saleSince := recipeMaxMovementID(t, db)
	order1, err := createRecipeGoldenOrder(t, []OrderItemInput{
		recipeItemInput("prod-g-latte", 2, ""),
		recipeItemInput("prod-g-mocha", 1, "var-g-mocha-large"),
	})
	if err != nil {
		t.Fatal(err)
	}
	ids1 := orderItemIDs(t, db, order1.OrderID)
	assertRecipeState(t, "after sale", db, g, ids1, saleSince,
		g.Expected.AfterSale.Stocks, g.Expected.AfterSale.Movements)
	for i, want := range g.Expected.AfterSale.Snapshots {
		var raw sql.NullString
		var ingredientCost sql.NullFloat64
		var ingredientCostKnown int
		if err := db.QueryRow(`SELECT recipe_snapshot, ingredient_cost, COALESCE(ingredient_cost_known, 0)
			FROM order_items WHERE id = ?`, ids1[i]).Scan(&raw, &ingredientCost, &ingredientCostKnown); err != nil {
			t.Fatal(err)
		}
		snap := inventory.ParseRecipeSnapshot(raw.String)
		components := map[string]float64{}
		mismatch := false
		if snap != nil {
			for _, c := range snap.Components {
				components[c.SupplyID] = c.Quantity
				wantCost := want.ComponentCosts[c.SupplyID]
				if (c.UnitCost == nil) != (wantCost.UnitCost == nil) || (c.LineCost == nil) != (wantCost.LineCost == nil) ||
					(c.UnitCost != nil && *c.UnitCost != *wantCost.UnitCost) ||
					(c.LineCost != nil && *c.LineCost != *wantCost.LineCost) {
					mismatch = true
				}
			}
			if snap.CostKnown != want.CostKnown ||
				(snap.TotalIngredientCost == nil) != (want.TotalIngredientCost == nil) ||
				(snap.TotalIngredientCost != nil && *snap.TotalIngredientCost != *want.TotalIngredientCost) {
				mismatch = true
			}
		}
		if (ingredientCost.Valid) != (want.IngredientCost != nil) ||
			(ingredientCost.Valid && ingredientCost.Float64 != *want.IngredientCost) ||
			ingredientCostKnown != want.IngredientCostKnown {
			mismatch = true
		}
		if snap == nil || snap.ProductID != want.ProductID || snap.YieldQuantity != want.YieldQuantity ||
			!reflect.DeepEqual(components, want.Components) || mismatch {
			t.Fatalf("item %d recipe_snapshot = %s, ingredient_cost = %v/%d, want %+v",
				i+1, raw.String, ingredientCost, ingredientCostKnown, want)
		}
	}
	cancelSince := recipeMaxMovementID(t, db)
	if _, err := RemoveOrderItem(owner, order1.OrderID, ids1[0], "", "", ""); err != nil {
		t.Fatal(err)
	}
	assertRecipeState(t, "after cancel", db, g, ids1, cancelSince,
		g.Expected.AfterCancel.Stocks, g.Expected.AfterCancel.Movements)

	// 2. Sale and void of an in-progress item.
	voidSaleSince := recipeMaxMovementID(t, db)
	order2, err := createRecipeGoldenOrder(t, []OrderItemInput{recipeItemInput("prod-g-mocha", 1, "var-g-mocha-large")})
	if err != nil {
		t.Fatal(err)
	}
	ids2 := orderItemIDs(t, db, order2.OrderID)
	assertRecipeState(t, "void sale", db, g, ids2, voidSaleSince,
		g.Expected.VoidSale.Stocks, g.Expected.VoidSale.Movements)
	if _, err := db.Exec(`UPDATE order_items SET status = 'preparing' WHERE id = ?`, ids2[0]); err != nil {
		t.Fatal(err)
	}
	voidSince := recipeMaxMovementID(t, db)
	if _, err := RemoveOrderItem(owner, order2.OrderID, ids2[0], "", "", "1234"); err != nil {
		t.Fatal(err)
	}
	assertRecipeState(t, "after void", db, g, ids2, voidSince,
		g.Expected.AfterVoid.Stocks, g.Expected.AfterVoid.Movements)

	// 3. Sale and refund of a paid item.
	refundSaleSince := recipeMaxMovementID(t, db)
	paid, err := Checkout(QuoteInput{
		Items:     []QuoteItem{{ProductID: "prod-g-mocha", Quantity: 1, VariantID: "var-g-mocha-large"}},
		OrderType: "takeaway",
	}, "tbl-1c27b5d3", "1", 100000)
	if err != nil {
		t.Fatal(err)
	}
	ids3 := orderItemIDs(t, db, paid.OrderID)
	assertRecipeState(t, "refund sale", db, g, ids3, refundSaleSince,
		g.Expected.RefundSale.Stocks, g.Expected.RefundSale.Movements)
	if _, err := db.Exec(`UPDATE order_items SET status = 'served' WHERE id = ?`, ids3[0]); err != nil {
		t.Fatal(err)
	}
	refundSince := recipeMaxMovementID(t, db)
	if _, err := refunds.Create(owner, refunds.Input{
		BillID: paid.BillID, OrderItemID: ids3[0], Method: "cash", Reason: "returned", ApproverID: owner, Pin: "1234",
	}); err != nil {
		t.Fatal(err)
	}
	assertRecipeState(t, "after refund", db, g, ids3, refundSince,
		g.Expected.AfterRefund.Stocks, g.Expected.AfterRefund.Movements)
}
