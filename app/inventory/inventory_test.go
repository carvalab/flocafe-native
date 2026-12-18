package inventory

import (
	"app/internal/testdb"
	"database/sql"
	"math"
	"strings"
	"testing"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-8 }

func fp(v float64) *float64 { return &v }

func TestSupplyLifecycleAndMovements(t *testing.T) {
	copyDB(t)
	sup, err := SaveSupply(SupplyInput{Name: "  Espresso Beans  ", BaseUnit: "kg", OpeningStock: 5, LowStockThreshold: fp(1), UnitCost: fp(2), Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if sup.ID == "" || sup.Name != "Espresso Beans" || sup.BaseUnit != "kg" || !near(sup.StockQuantity, 5) || !sup.Active {
		t.Fatalf("supply = %+v", sup)
	}
	if sup.LowStockThreshold == nil || !near(*sup.LowStockThreshold, 1) || sup.UnitCost == nil || !near(*sup.UnitCost, 2) {
		t.Fatalf("supply costs = %+v", sup)
	}
	if _, err := SaveSupply(SupplyInput{Name: "   ", BaseUnit: "kg", Active: true}); err == nil {
		t.Fatal("expected name error")
	}
	if _, err := SaveSupply(SupplyInput{Name: "Bad Unit", BaseUnit: "oz", Active: true}); err == nil {
		t.Fatal("expected unit error")
	}
	if _, err := SaveSupply(SupplyInput{Name: "Neg", BaseUnit: "kg", LowStockThreshold: fp(-1), Active: true}); err == nil {
		t.Fatal("expected threshold error")
	}
	if _, err := SaveSupply(SupplyInput{Name: "NegCost", BaseUnit: "kg", UnitCost: fp(-2), Active: true}); err == nil {
		t.Fatal("expected cost error")
	}

	// receive 500 g converts to 0.5 kg; weighted unit cost = (5*2 + 0.5*4)/5.5
	rec, err := RecordMovement(MovementInput{SupplyID: sup.ID, Type: "receive", Quantity: 500, Unit: "g", UnitCost: fp(4)})
	if err != nil {
		t.Fatal(err)
	}
	if !near(rec.QuantityDelta, 0.5) || !near(rec.StockAfter, 5.5) || rec.Reason != "" {
		t.Fatalf("receive = %+v", rec)
	}
	if _, err := RecordMovement(MovementInput{SupplyID: sup.ID, Type: "waste", Quantity: 1}); err == nil {
		t.Fatal("expected waste reason error")
	}
	waste, err := RecordMovement(MovementInput{SupplyID: sup.ID, Type: "waste", Quantity: 200, Unit: "g", Reason: "spilled"})
	if err != nil {
		t.Fatal(err)
	}
	if !near(waste.QuantityDelta, -0.2) || !near(waste.StockAfter, 5.3) || waste.Reason != "spilled" {
		t.Fatalf("waste = %+v", waste)
	}
	count, err := RecordMovement(MovementInput{SupplyID: sup.ID, Type: "count", Quantity: 4, Unit: "kg"})
	if err != nil {
		t.Fatal(err)
	}
	if !near(count.QuantityDelta, -1.3) || !near(count.StockAfter, 4) {
		t.Fatalf("count = %+v", count)
	}
	if _, err := RecordMovement(MovementInput{SupplyID: sup.ID, Type: "adjustment", Quantity: 0}); err == nil {
		t.Fatal("expected zero adjustment error")
	}
	if _, err := RecordMovement(MovementInput{SupplyID: sup.ID, Type: "receive", Quantity: -1}); err == nil {
		t.Fatal("expected negative receive error")
	}

	up := sup.ID
	thr := 2.0
	edited, err := SaveSupply(SupplyInput{ID: up, Name: "Beans", BaseUnit: "kg", LowStockThreshold: &thr, Active: false})
	if err != nil {
		t.Fatal(err)
	}
	if edited.Name != "Beans" || edited.Active || edited.LowStockThreshold == nil || !near(*edited.LowStockThreshold, 2) || !near(edited.StockQuantity, 4) {
		t.Fatalf("edited = %+v", edited)
	}

	all, err := ListSupplies(SupplyFilter{IncludeInactive: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].ID != sup.ID || all[0].IsLowStock {
		t.Fatalf("list = %+v", all)
	}
	active, err := ListSupplies(SupplyFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("active list = %+v", active)
	}
	page, err := ListMovements(MovementFilter{SupplyID: sup.ID, PerPage: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Movements) != 2 || page.NextCursor == nil {
		t.Fatalf("movement page = %+v", page)
	}

	if err := DeleteSupply(sup.ID); err != nil {
		t.Fatal(err)
	}
	all, _ = ListSupplies(SupplyFilter{IncludeInactive: true})
	if len(all) != 0 {
		t.Fatalf("soft deleted supply still listed: %+v", all)
	}
}

func TestDeleteSupplyBlockedByRecipe(t *testing.T) {
	dbFile := copyDB(t)
	sup, err := SaveSupply(SupplyInput{Name: "Milk", BaseUnit: "l", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	db, _ := sql.Open("sqlite3", "file:"+dbFile)
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS recipes (id TEXT PRIMARY KEY, product_id TEXT NOT NULL, yield_quantity REAL NOT NULL DEFAULT 1, is_active INTEGER NOT NULL DEFAULT 1, created_at TEXT, updated_at TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS recipe_items (id TEXT PRIMARY KEY, recipe_id TEXT NOT NULL, supply_id TEXT NOT NULL, quantity REAL NOT NULL, unit TEXT NOT NULL, created_at TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO recipes (id, product_id) VALUES ('r1', 'prod-demo-butter-chicken')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO recipe_items (id, recipe_id, supply_id, quantity, unit) VALUES ('ri1', 'r1', ?, 1, 'l')`, sup.ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteSupply(sup.ID); err == nil || !strings.Contains(err.Error(), "recipe") {
		t.Fatalf("expected recipe-linked delete error, got %v", err)
	}
}

func TestSuppliesCSVExportImport(t *testing.T) {
	copyDB(t)
	if _, err := SaveSupply(SupplyInput{Name: "Whole Milk", BaseUnit: "l", OpeningStock: 20, LowStockThreshold: fp(5), Active: true}); err != nil {
		t.Fatal(err)
	}
	csv, err := ExportSuppliesCSV()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(csv, "name,base_unit,opening_stock,low_stock_threshold,is_active,flo_csv_encoding\n") ||
		!strings.Contains(csv, "Whole Milk,l,20,5,yes,quote-v1") {
		t.Fatalf("export = %q", csv)
	}

	text := "name,base_unit,opening_stock,low_stock_threshold,is_active\nOat Milk,l,8,2,yes\nWhole Milk,l,3,1,yes\nBad Row,oz,1,0,yes\n"
	plan, err := ImportSupplies(text, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.ToCreate) != 1 || plan.ToCreate[0].Name != "Oat Milk" || len(plan.SkippedExisting) != 1 || len(plan.Errors) != 1 || plan.ReviewToken == "" {
		t.Fatalf("plan = %+v", plan)
	}
	if _, err := ImportSupplies(text, false, "wrong"); err == nil {
		t.Fatal("expected review token error")
	}
	done, err := ImportSupplies(text, false, plan.ReviewToken)
	if err != nil {
		t.Fatal(err)
	}
	if done.Created != 1 || done.BatchID == "" {
		t.Fatalf("done = %+v", done)
	}
	list, _ := ListSupplies(SupplyFilter{})
	var oat Supply
	for _, s := range list {
		if s.Name == "Oat Milk" {
			oat = s
		}
	}
	if !near(oat.StockQuantity, 8) || oat.LowStockThreshold == nil || !near(*oat.LowStockThreshold, 2) {
		t.Fatalf("imported supply = %+v", oat)
	}
	mv, _ := ListMovements(MovementFilter{SupplyID: oat.ID})
	if len(mv.Movements) != 1 || mv.Movements[0].MovementType != "count" || mv.Movements[0].Reason != "csv_import" {
		t.Fatalf("import movements = %+v", mv.Movements)
	}
}
