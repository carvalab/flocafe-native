package pos

import (
	"database/sql"
	"os"
	"testing"

	"app/internal/testdb"
)

// FloCafe main/routes/orders.ts:6597-6612: the void adjustment row copies the
// item's variant_selection and modifier_selection.
func TestVoidAdjustmentKeepsVariantSelection(t *testing.T) {
	testdb.Copy(t)
	selection := `{"id":"var-bc-large","name":"Large","price":360,"sku":"BC-L"}`
	modifiers := `[{"id":"ad-cheese","name":"Extra Cheese","price":30,"quantity":1}]`
	created, err := CreateOrderAs(testOwner, CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 360, Total: 360, PayableTotal: 360,
		Items: []OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken",
			UnitPrice: 360, Quantity: 1, Subtotal: 360, Total: 360, TaxBreakdownJSON: "[]", TaxType: "none",
			VariantSelectionJSON: selection}},
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var itemID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ?`, created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_items SET status = 'preparing', modifier_selection = ? WHERE id = ?`, modifiers, itemID); err != nil {
		t.Fatal(err)
	}
	if _, err := RemoveOrderItem(testOwner, created.OrderID, itemID, "void test", testOwner, "1234"); err != nil {
		t.Fatal(err)
	}
	var variant, modifier string
	if err := db.QueryRow(`SELECT COALESCE(variant_selection,''), COALESCE(modifier_selection,'')
		FROM order_items WHERE order_id = ? AND status = 'void_adjustment'`, created.OrderID).Scan(&variant, &modifier); err != nil {
		t.Fatal(err)
	}
	if variant != selection || modifier != modifiers {
		t.Fatalf("void row variant=%q modifier=%q", variant, modifier)
	}
}
