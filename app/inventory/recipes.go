package inventory

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"app/store"
	"app/tax"
)

// RecipeItem is one ingredient of a product recipe, like FloCafe's
// RecipeComponent (main/services/recipes.ts:43-52).
type RecipeItem struct {
	SupplyID       string   `json:"supplyID"`
	SupplyName     string   `json:"supplyName"`
	BaseUnit       string   `json:"baseUnit"`
	Quantity       float64  `json:"quantity"`
	Unit           string   `json:"unit"`
	QuantityInBase float64  `json:"quantityInBase"`
	SupplyUnitCost *float64 `json:"supplyUnitCost"`
}

// RecipeRecord is the recipe of one product (main/services/recipes.ts:80-92).
type RecipeRecord struct {
	ID            string       `json:"id"`
	ProductID     string       `json:"productID"`
	ProductName   string       `json:"productName"`
	YieldQuantity float64      `json:"yieldQuantity"`
	IsActive      bool         `json:"isActive"`
	Items         []RecipeItem `json:"items"`
}

type RecipeItemInput struct {
	SupplyID string  `json:"supplyID"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
}

type RecipeInput struct {
	ProductID     string            `json:"productID"`
	YieldQuantity *float64          `json:"yieldQuantity"`
	IsActive      *bool             `json:"isActive"`
	Items         []RecipeItemInput `json:"items"`
}

// RecipeSnapshot is the per-order-item copy of the scaled recipe
// (main/services/recipes.ts:54-67). Sale, cancel and restore read only it.
type RecipeSnapshot struct {
	RecipeID            string                    `json:"recipe_id"`
	ProductID           string                    `json:"product_id"`
	YieldQuantity       float64                   `json:"yield_quantity"`
	CostKnown           bool                      `json:"cost_known"`
	TotalIngredientCost *float64                  `json:"total_ingredient_cost"`
	Components          []RecipeSnapshotComponent `json:"components"`
}

type RecipeSnapshotComponent struct {
	SupplyID   string   `json:"supply_id"`
	SupplyName string   `json:"supply_name"`
	BaseUnit   string   `json:"base_unit"`
	Quantity   float64  `json:"quantity"`
	UnitCost   *float64 `json:"unit_cost"`
	LineCost   *float64 `json:"line_cost"`
}

// recipeCurrencyDecimals mirrors resolveDbCurrencyFractionDigits
// (main/services/supplies.ts:27-38): the tenant currency, else 2.
func recipeCurrencyDecimals(q queryer) int {
	var currency sql.NullString
	if q.QueryRow(`SELECT value FROM settings WHERE key = 'currency'`).Scan(&currency) != nil ||
		strings.TrimSpace(currency.String) == "" {
		return 2
	}
	return tax.CurrencyDecimals(currency.String)
}

var supplyUnits = []string{"each", "g", "kg", "ml", "l"}

// recipeUnit mirrors assertSupplyUnit (main/services/units.ts:49-58).
func recipeUnit(value, field string) (string, error) {
	if !validUnit(value) {
		return "", fmt.Errorf("%s must be one of: %s", field, strings.Join(supplyUnits, ", "))
	}
	return value, nil
}

// recipeConvert mirrors convertQuantity (main/services/units.ts:71-89).
func recipeConvert(quantity float64, from, to string) (float64, error) {
	if math.IsNaN(quantity) || math.IsInf(quantity, 0) {
		return 0, fmt.Errorf("quantity must be a finite number")
	}
	if unitDimensions[from] != unitDimensions[to] {
		return 0, fmt.Errorf("Cannot convert between units of different dimensions (%s → %s)", from, to)
	}
	if from == to {
		return roundQty(quantity), nil
	}
	return roundQty(quantity * unitToBase[from] / unitToBase[to]), nil
}

// recipePositive mirrors assertPositiveFinite (main/services/recipes.ts:96-112).
func recipePositive(value float64, field string) (float64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("%s must be a finite number", field)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", field)
	}
	return value, nil
}

// GetRecipeByProduct returns the recipe of a product, or nil when it has none.
func GetRecipeByProduct(productID string) (*RecipeRecord, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return nil, err
	}
	return getRecipeByProductQ(db, productID)
}

func getRecipeByProductQ(q queryer, productID string) (*RecipeRecord, error) {
	var r RecipeRecord
	var active int
	var productName sql.NullString
	err := q.QueryRow(`SELECT r.id, r.product_id, p.name, r.yield_quantity, COALESCE(r.is_active, 0)
		FROM recipes r LEFT JOIN products p ON p.id = r.product_id WHERE r.product_id = ?`, productID).
		Scan(&r.ID, &r.ProductID, &productName, &r.YieldQuantity, &active)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.ProductName = productName.String
	r.IsActive = active != 0
	rows, err := q.Query(`SELECT ri.supply_id, s.name, s.base_unit, ri.quantity, ri.unit, s.unit_cost
		FROM recipe_items ri JOIN supplies s ON s.id = ri.supply_id
		WHERE ri.recipe_id = ? ORDER BY ri.created_at, ri.id`, r.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	r.Items = []RecipeItem{}
	for rows.Next() {
		var it RecipeItem
		var unitCost sql.NullFloat64
		if err := rows.Scan(&it.SupplyID, &it.SupplyName, &it.BaseUnit, &it.Quantity, &it.Unit, &unitCost); err != nil {
			return nil, err
		}
		if unitCost.Valid {
			it.SupplyUnitCost = &unitCost.Float64
		}
		it.QuantityInBase, err = recipeConvert(it.Quantity, it.Unit, it.BaseUnit)
		if err != nil {
			return nil, err
		}
		r.Items = append(r.Items, it)
	}
	return &r, rows.Err()
}

// SaveRecipe validates and stores the recipe of one product, with FloCafe's
// rules and messages (main/services/recipes.ts:189-272).
func SaveRecipe(in RecipeInput) (*RecipeRecord, error) {
	productID := strings.TrimSpace(in.ProductID)
	if productID == "" {
		return nil, fmt.Errorf("product_id is required")
	}
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return nil, err
	}
	var exists int
	if err := db.QueryRow(`SELECT 1 FROM products WHERE id = ?`, productID).Scan(&exists); err == sql.ErrNoRows {
		return nil, fmt.Errorf("Product not found")
	} else if err != nil {
		return nil, err
	}
	if len(in.Items) == 0 {
		return nil, fmt.Errorf("items must contain at least one supply")
	}
	type normalized struct {
		supplyID string
		quantity float64
		unit     string
	}
	seen := map[string]bool{}
	items := make([]normalized, 0, len(in.Items))
	for _, item := range in.Items {
		supplyID := strings.TrimSpace(item.SupplyID)
		if supplyID == "" {
			return nil, fmt.Errorf("each item requires a supply_id")
		}
		if seen[supplyID] {
			return nil, fmt.Errorf("duplicate supply_id in recipe")
		}
		seen[supplyID] = true
		var baseUnit string
		err := db.QueryRow(`SELECT base_unit FROM supplies WHERE id = ? AND deleted_at IS NULL`, supplyID).Scan(&baseUnit)
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("Supply %s not found", supplyID)
		}
		if err != nil {
			return nil, err
		}
		quantity, err := recipePositive(item.Quantity, "item.quantity")
		if err != nil {
			return nil, err
		}
		unit, err := recipeUnit(item.Unit, "item.unit")
		if err != nil {
			return nil, err
		}
		// Validate convertibility at save time so depletion cannot fail later.
		if _, err := recipeConvert(quantity, unit, baseUnit); err != nil {
			return nil, err
		}
		items = append(items, normalized{supplyID: supplyID, quantity: quantity, unit: unit})
	}
	yield := 1.0
	if in.YieldQuantity != nil {
		yield, err = recipePositive(*in.YieldQuantity, "yield_quantity")
		if err != nil {
			return nil, err
		}
	}
	isActive := 1
	if in.IsActive != nil && !*in.IsActive {
		isActive = 0
	}
	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRow(`SELECT id FROM recipes WHERE product_id = ?`, productID).Scan(&id)
	switch {
	case err == sql.ErrNoRows:
		id = newID("rcp_")
		if _, err := tx.Exec(`INSERT INTO recipes (id, product_id, yield_quantity, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, id, productID, yield, isActive, now, now); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		if _, err := tx.Exec(`UPDATE recipes SET yield_quantity = ?, is_active = ?, updated_at = ? WHERE id = ?`,
			yield, isActive, now, id); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(`DELETE FROM recipe_items WHERE recipe_id = ?`, id); err != nil {
			return nil, err
		}
	}
	for _, item := range items {
		if _, err := tx.Exec(`INSERT INTO recipe_items (id, recipe_id, supply_id, quantity, unit, created_at)
			VALUES (?, ?, ?, ?, ?, ?)`, newID("rci_"), id, item.supplyID, item.quantity, item.unit, now); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return getRecipeByProductQ(db, productID)
}

// DeleteRecipe removes the recipe of a product and its items
// (main/services/recipes.ts:275-286).
func DeleteRecipe(productID string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return err
	}
	var id string
	err = db.QueryRow(`SELECT id FROM recipes WHERE product_id = ?`, productID).Scan(&id)
	if err == sql.ErrNoRows {
		return fmt.Errorf("Recipe not found")
	}
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM recipe_items WHERE recipe_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM recipes WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// BuildRecipeSnapshot builds the scaled copy of a product's active recipe for
// an order quantity and a variant portion (main/services/recipes.ts:349-407).
func BuildRecipeSnapshot(tx *sql.Tx, productID, variantID string, quantity float64) (*RecipeSnapshot, error) {
	recipe, err := getRecipeByProductQ(tx, productID)
	if err != nil {
		return nil, err
	}
	if recipe == nil || !recipe.IsActive || len(recipe.Items) == 0 {
		return nil, nil
	}
	if quantity <= 0 || math.IsNaN(quantity) || math.IsInf(quantity, 0) {
		return nil, nil
	}
	multiplier := 1.0
	if variantID != "" && tableExistsQ(tx, "product_variants") && columnsOf(tx, "product_variants")["recipe_multiplier"] {
		err := tx.QueryRow(`SELECT recipe_multiplier FROM product_variants WHERE id = ? AND product_id = ?`,
			variantID, productID).Scan(&multiplier)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		if err == sql.ErrNoRows {
			multiplier = 1
		}
	}
	if multiplier <= 0 || math.IsNaN(multiplier) || math.IsInf(multiplier, 0) {
		return nil, fmt.Errorf("recipe multiplier must be a positive finite number")
	}
	scale := (quantity * multiplier) / recipe.YieldQuantity
	snap := &RecipeSnapshot{
		RecipeID: recipe.ID, ProductID: recipe.ProductID,
		YieldQuantity: recipe.YieldQuantity, Components: make([]RecipeSnapshotComponent, 0, len(recipe.Items)),
	}
	costKnown := len(recipe.Items) > 0
	total := decimal.Zero
	for _, item := range recipe.Items {
		component := RecipeSnapshotComponent{
			SupplyID: item.SupplyID, SupplyName: item.SupplyName, BaseUnit: item.BaseUnit,
			Quantity: roundQty(item.QuantityInBase * scale),
		}
		if item.SupplyUnitCost == nil || math.IsNaN(*item.SupplyUnitCost) || math.IsInf(*item.SupplyUnitCost, 0) {
			costKnown = false
		} else {
			unitCost := *item.SupplyUnitCost
			lineCost := roundCost10(component.Quantity * unitCost)
			component.UnitCost = &unitCost
			component.LineCost = &lineCost
			total = total.Add(decimal.NewFromFloat(component.Quantity).Mul(decimal.NewFromFloat(unitCost)))
		}
		snap.Components = append(snap.Components, component)
	}
	snap.CostKnown = costKnown
	if costKnown {
		rounded, _ := total.Round(int32(recipeCurrencyDecimals(tx))).Float64()
		if rounded == 0 {
			rounded = 0
		}
		snap.TotalIngredientCost = &rounded
	}
	return snap, nil
}

// ParseRecipeSnapshot reads a stored order_items.recipe_snapshot value.
func ParseRecipeSnapshot(raw string) *RecipeSnapshot {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var snap RecipeSnapshot
	if json.Unmarshal([]byte(raw), &snap) != nil || snap.Components == nil {
		return nil
	}
	return &snap
}

// ApplyRecipeSnapshot moves supply stock for every snapshot component:
// deplete on sale, restore on cancel (main/services/recipes.ts:493-520).
func ApplyRecipeSnapshot(tx *sql.Tx, snap *RecipeSnapshot, deplete bool, actorID, refID, now string) error {
	movementType, reason, sign := "recipe_restore", "Recipe restore", 1.0
	if deplete {
		movementType, reason, sign = "recipe_depletion", "Recipe depletion", -1.0
	}
	for _, c := range snap.Components {
		magnitude := roundQty(math.Abs(c.Quantity))
		if magnitude == 0 {
			continue
		}
		if _, err := applyStockChange(tx, stockChange{
			SupplyID: c.SupplyID, Delta: sign * magnitude, Type: movementType, Unit: c.BaseUnit,
			Reason: reason, ActorID: actorID, RefType: "order_item", RefID: refID, Now: now,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ApplyRecipeSaleDeduction stores the item's recipe snapshot and depletes the
// supplies it names (main/routes/orders.ts:1258, 1337-1342).
func ApplyRecipeSaleDeduction(tx *sql.Tx, productID, variantID string, quantity float64, itemID int64, now string) error {
	snap, err := BuildRecipeSnapshot(tx, productID, variantID, quantity)
	if err != nil || snap == nil {
		return err
	}
	refID := strconv.FormatInt(itemID, 10)
	itemCols := columnsOf(tx, "order_items")
	sets := []string{}
	args := []any{}
	if itemCols["recipe_snapshot"] {
		raw, err := json.Marshal(snap)
		if err != nil {
			return err
		}
		sets = append(sets, "recipe_snapshot = ?")
		args = append(args, string(raw))
	}
	// extractOrderItemCostFromSnapshot (main/services/recipes.ts:456-471).
	if itemCols["ingredient_cost"] || itemCols["ingredient_cost_known"] {
		known := 0
		if snap.CostKnown && snap.TotalIngredientCost != nil {
			known = 1
		}
		if itemCols["ingredient_cost"] {
			sets = append(sets, "ingredient_cost = ?")
			if known == 1 {
				args = append(args, *snap.TotalIngredientCost)
			} else {
				args = append(args, nil)
			}
		}
		if itemCols["ingredient_cost_known"] {
			sets = append(sets, "ingredient_cost_known = ?")
			args = append(args, known)
		}
	}
	if len(sets) > 0 {
		args = append(args, itemID)
		if _, err := tx.Exec(`UPDATE order_items SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
			return err
		}
	}
	actor, err := defaultActorID(tx)
	if err != nil {
		return err
	}
	return ApplyRecipeSnapshot(tx, snap, true, actor, refID, now)
}

// RestoreRecipeStock returns the supply stock recorded on an order item's
// recipe snapshot (main/routes/orders.ts:1450-1456).
func RestoreRecipeStock(tx *sql.Tx, itemID int64, timestamp, actorID, now string) error {
	if !columnsOf(tx, "order_items")["recipe_snapshot"] {
		return nil
	}
	var raw sql.NullString
	err := tx.QueryRow(`SELECT recipe_snapshot FROM order_items WHERE id = ?`, itemID).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	snap := ParseRecipeSnapshot(raw.String)
	if snap == nil {
		return nil
	}
	if actorID == "" {
		if actorID, err = defaultActorID(tx); err != nil {
			return err
		}
	}
	return ApplyRecipeSnapshot(tx, snap, false, actorID, fmt.Sprintf("%d:%s", itemID, timestamp), now)
}
