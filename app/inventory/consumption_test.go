package inventory

import "testing"

// Daily use, as FloCafe's recordSupplyMovementInTxn (main/services/supplies.ts):
// stock goes down, valued at the average cost, which it never changes.
func TestDailyUseTakesStockAtTheAverageCost(t *testing.T) {
	copyDB(t)
	sup, err := SaveSupply(SupplyInput{Name: "Napkins", BaseUnit: "each", OpeningStock: 100, UnitCost: fp(0.25), Active: true})
	if err != nil {
		t.Fatal(err)
	}
	m, err := RecordMovement(MovementInput{SupplyID: sup.ID, Type: "consumption", Quantity: 30})
	if err != nil {
		t.Fatal(err)
	}
	if m.QuantityDelta != -30 || m.StockAfter != 70 || m.UnitCost == nil || *m.UnitCost != 0.25 ||
		m.TotalCost == nil || *m.TotalCost != 7.5 || m.UnitCostAfter == nil || *m.UnitCostAfter != 0.25 {
		t.Fatalf("movement %+v", m)
	}
	_, err = RecordMovement(MovementInput{SupplyID: sup.ID, Type: "consumption", Quantity: -1})
	if err == nil || err.Error() != "consumption quantity must be positive" {
		t.Fatalf("negative daily use: %v", err)
	}
}
