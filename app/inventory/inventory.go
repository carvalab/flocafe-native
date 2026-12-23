// Package inventory manages FloCafe supplies, their stock movements, supplies
// CSV import/export and the product stock a POS sale consumes.
package inventory

import (
	"database/sql"
	"fmt"
	"math"
	"strings"

	"app/store"
)

// ListSupplies returns active supplies (or all, with inactive and low stock filters).
func ListSupplies(f SupplyFilter) ([]Supply, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return nil, err
	}
	return listSupplyRows(db, f)
}

// SaveSupply creates a supply with an optional opening balance or edits an existing one.
func SaveSupply(in SupplyInput) (Supply, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Supply{}, fmt.Errorf("name is required")
	}
	if len(name) > 200 {
		return Supply{}, fmt.Errorf("name is too long")
	}
	threshold, err := normalizeOptional(in.LowStockThreshold, "low_stock_threshold", false)
	if err != nil {
		return Supply{}, err
	}
	unitCost, err := normalizeOptional(in.UnitCost, "unit_cost", false)
	if err != nil {
		return Supply{}, err
	}
	if math.IsNaN(in.OpeningStock) || math.IsInf(in.OpeningStock, 0) {
		return Supply{}, fmt.Errorf("stock_quantity must be a finite number")
	}
	db, err := store.Open()
	if err != nil {
		return Supply{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return Supply{}, err
	}
	baseUnit := strings.TrimSpace(in.BaseUnit)
	if !validUnit(baseUnit) {
		return Supply{}, fmt.Errorf("base_unit must be one of: each, g, kg, ml, l")
	}
	now := store.NowDB()
	if in.ID == "" {
		actor, err := defaultActorID(db)
		if err != nil {
			return Supply{}, err
		}
		id := newID("sup_")
		if err := insertSupply(db, id, name, baseUnit, threshold, unitCost, in.Active, now); err != nil {
			return Supply{}, err
		}
		opening := roundQty(in.OpeningStock)
		if opening != 0 {
			var mvUnitCost, mvTotal, afterCost *float64
			if unitCost != nil && opening > 0 {
				mvUnitCost = unitCost
				total := roundMoney(opening*(*unitCost), currencyDecimals(db))
				mvTotal = &total
				afterCost = unitCost
			}
			if _, err := applyStockChange(db, stockChange{
				SupplyID: id, Delta: opening, Type: "adjustment", Unit: baseUnit,
				UnitCost: mvUnitCost, TotalCost: mvTotal, UnitCostAfter: afterCost,
				Reason: "Opening balance", ActorID: actor, RefType: "opening_balance", RefID: id, Now: now,
			}); err != nil {
				return Supply{}, err
			}
		}
		return getSupplyRow(db, id)
	}
	if _, err := getSupplyRow(db, in.ID); err != nil {
		return Supply{}, err
	}
	if err := updateSupplyRow(db, in.ID, name, threshold, unitCost, in.Active, now); err != nil {
		return Supply{}, err
	}
	return getSupplyRow(db, in.ID)
}

// DeleteSupply soft-deletes a supply unless a recipe uses it.
func DeleteSupply(id string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return err
	}
	if _, err := getSupplyRow(db, id); err != nil {
		return err
	}
	linked, err := supplyRecipeLinked(db, id)
	if err != nil {
		return err
	}
	if linked {
		return fmt.Errorf("Cannot delete a supply used by a recipe")
	}
	return softDeleteSupplyRow(db, id, store.NowDB())
}

type stockChange struct {
	SupplyID      string
	Delta         float64
	Type          string
	Unit          string
	UnitCost      *float64
	TotalCost     *float64
	UnitCostAfter *float64
	Reason        string
	ActorID       string
	RefType       string
	RefID         string
	Now           string
}

func applyStockChange(q queryer, c stockChange) (int64, error) {
	stock, oldCost, baseUnit, err := readRawSupply(q, c.SupplyID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("Supply not found")
		}
		return 0, err
	}
	if c.ActorID == "" {
		return 0, fmt.Errorf("actor_user_id is required")
	}
	unit := c.Unit
	if unit == "" {
		unit = baseUnit
	}
	delta, err := convertQty(c.Delta, unit, baseUnit)
	if err != nil {
		return 0, err
	}
	if delta == 0 && c.Type != "count" {
		return 0, fmt.Errorf("quantity_delta is too small to change stock")
	}
	after := roundQty(stock + delta)
	nextCost := c.UnitCostAfter
	if nextCost == nil && oldCost.Valid {
		v := oldCost.Float64
		nextCost = &v
	}
	if err := updateSupplyStock(q, c.SupplyID, after, nextCost, c.Now); err != nil {
		return 0, err
	}
	return insertSupplyMovement(q, Movement{
		SupplyID: c.SupplyID, QuantityDelta: delta, MovementType: c.Type, Unit: baseUnit,
		StockAfter: after, UnitCost: c.UnitCost, TotalCost: c.TotalCost, UnitCostAfter: nextCost,
		Reason: c.Reason, ActorUserID: c.ActorID, ReferenceType: c.RefType, ReferenceID: c.RefID,
	}, c.Now)
}

// RecordMovement records a manual receive, count, adjustment, waste or daily use
// (consumption) movement.
func RecordMovement(in MovementInput) (Movement, error) {
	db, err := store.Open()
	if err != nil {
		return Movement{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return Movement{}, err
	}
	supply, err := getSupplyRow(db, in.SupplyID)
	if err != nil {
		return Movement{}, err
	}
	actor, err := defaultActorID(db)
	if err != nil {
		return Movement{}, err
	}
	if math.IsNaN(in.Quantity) || math.IsInf(in.Quantity, 0) {
		return Movement{}, fmt.Errorf("quantity must be a finite number")
	}
	unit := in.Unit
	if unit == "" {
		unit = supply.BaseUnit
	}
	if !validUnit(unit) {
		return Movement{}, fmt.Errorf("unit must be one of: each, g, kg, ml, l")
	}
	reason := strings.TrimSpace(in.Reason)
	if (in.Type == "adjustment" || in.Type == "waste") && reason == "" {
		return Movement{}, fmt.Errorf("reason is required for adjustment and waste movements")
	}
	if len(reason) > 500 {
		return Movement{}, fmt.Errorf("reason is too long")
	}
	hasUnitCost := in.UnitCost != nil
	hasTotalCost := in.TotalCost != nil
	if (hasUnitCost || hasTotalCost) && in.Type != "receive" {
		return Movement{}, fmt.Errorf("Purchase cost can only be recorded on receive movements")
	}
	var delta float64
	switch in.Type {
	case "receive":
		if in.Quantity <= 0 {
			return Movement{}, fmt.Errorf("receive quantity must be positive")
		}
		delta, err = convertQty(in.Quantity, unit, supply.BaseUnit)
	case "waste", "consumption":
		if in.Quantity <= 0 {
			return Movement{}, fmt.Errorf("%s quantity must be positive", in.Type)
		}
		delta, err = convertQty(-in.Quantity, unit, supply.BaseUnit)
	case "adjustment":
		if in.Quantity == 0 {
			return Movement{}, fmt.Errorf("adjustment quantity must be non-zero")
		}
		delta, err = convertQty(in.Quantity, unit, supply.BaseUnit)
	case "count":
		if in.Quantity < 0 {
			return Movement{}, fmt.Errorf("count quantity must be non-negative")
		}
		var target float64
		target, err = convertQty(in.Quantity, unit, supply.BaseUnit)
		delta = roundQty(target - supply.StockQuantity)
	default:
		return Movement{}, fmt.Errorf("movement_type must be one of: receive, count, adjustment, waste, consumption")
	}
	if err != nil {
		return Movement{}, err
	}
	oldCost := supply.UnitCost
	nextCost := oldCost
	var batchUnitCost, batchTotal *float64
	// Daily use is valued at the current average cost and never changes it.
	if in.Type == "consumption" && oldCost != nil {
		total := roundMoney(math.Abs(delta)*(*oldCost), currencyDecimals(db))
		batchUnitCost, batchTotal = oldCost, &total
	}
	if in.Type == "receive" && (hasUnitCost || hasTotalCost) {
		factor := unitToBase[unit] / unitToBase[supply.BaseUnit]
		if hasUnitCost {
			if *in.UnitCost < 0 {
				return Movement{}, fmt.Errorf("unit_cost must be a non-negative finite number")
			}
			base := roundCost10(*in.UnitCost / factor)
			batchUnitCost = &base
			var total float64
			if hasTotalCost {
				if *in.TotalCost < 0 {
					return Movement{}, fmt.Errorf("total_cost must be a non-negative finite number")
				}
				total = roundMoney(*in.TotalCost, currencyDecimals(db))
			} else {
				total = roundMoney(*in.UnitCost*in.Quantity, currencyDecimals(db))
			}
			batchTotal = &total
		} else if hasTotalCost {
			if *in.TotalCost < 0 {
				return Movement{}, fmt.Errorf("total_cost must be a non-negative finite number")
			}
			total := roundMoney(*in.TotalCost, currencyDecimals(db))
			batchTotal = &total
			base := roundCost10(*in.TotalCost / delta)
			batchUnitCost = &base
		}
		if batchUnitCost != nil {
			if oldCost == nil || supply.StockQuantity <= 0 {
				nextCost = batchUnitCost
			} else {
				weighted := (supply.StockQuantity*(*oldCost) + delta*(*batchUnitCost)) / (supply.StockQuantity + delta)
				rounded := roundCost10(weighted)
				nextCost = &rounded
			}
		}
	}
	id, err := applyStockChange(db, stockChange{
		SupplyID: in.SupplyID, Delta: delta, Type: in.Type, Unit: supply.BaseUnit,
		UnitCost: batchUnitCost, TotalCost: batchTotal, UnitCostAfter: nextCost,
		Reason: reason, ActorID: actor, RefType: in.ReferenceType, RefID: in.ReferenceID, Now: store.NowDB(),
	})
	if err != nil {
		return Movement{}, err
	}
	return getMovementRow(db, id)
}

// ListMovements returns one page of stock movements, newest first.
func ListMovements(f MovementFilter) (MovementPage, error) {
	db, err := store.Open()
	if err != nil {
		return MovementPage{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return MovementPage{}, err
	}
	perPage := f.PerPage
	if perPage <= 0 {
		perPage = 50
	}
	if perPage > 500 {
		perPage = 500
	}
	rows, err := listMovementRows(db, f)
	if err != nil {
		return MovementPage{}, err
	}
	page := MovementPage{Movements: rows}
	if len(rows) > perPage {
		page.Movements = rows[:perPage]
		last := page.Movements[len(page.Movements)-1].ID
		page.NextCursor = &last
	}
	return page, nil
}

// ResolveSale returns the product stock pool one sold line consumes, like
// FloCafe's resolveInventoryDeduction (product link or track_inventory).
func ResolveSale(tx *sql.Tx, productID string, quantity float64) (string, float64, error) {
	d, err := ResolveSaleForItem(tx, productID, "", quantity)
	if err != nil {
		return "", 0, err
	}
	return d.ProductID, d.DeductedQuantity, nil
}

// ApplySaleDeduction moves product stock for one sold order item and appends
// its sale movement. It runs inside the caller's transaction.
func ApplySaleDeduction(tx *sql.Tx, targetProductID string, deducted float64, itemID int64, now string) error {
	return ApplySaleDeductionForItem(tx, SaleDeduction{ProductID: targetProductID, DeductedQuantity: deducted}, itemID, now)
}
