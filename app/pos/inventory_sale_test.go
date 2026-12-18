package pos

import (
	"database/sql"
	"strings"
	"testing"
)

func TestCreateOrderDeductsTrackedProductStockLikeFloCafe(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE products SET track_inventory = 1, stock_quantity = 10 WHERE id = 'prod-demo-butter-chicken'`); err != nil {
		t.Fatal(err)
	}
	var ordersBefore int
	if err := db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&ordersBefore); err != nil {
		t.Fatal(err)
	}
	created, err := CreateOrder(CreateOrderInput{
		TableID:      "tbl-1c27b5d3",
		OrderType:    "dine_in",
		Subtotal:     640,
		Total:        640,
		PayableTotal: 640,
		Items:        []OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320, Quantity: 2, Subtotal: 640, Total: 640, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var stock float64
	if err := db.QueryRow(`SELECT stock_quantity FROM products WHERE id = 'prod-demo-butter-chicken'`).Scan(&stock); err != nil {
		t.Fatal(err)
	}
	if stock != 8 {
		t.Fatalf("stock_quantity = %v, want 8", stock)
	}
	var delta, after float64
	var kind, refType, actor string
	var refID string
	if err := db.QueryRow(`SELECT quantity_delta, movement_type, reference_type, reference_id, stock_after, actor_user_id
		FROM inventory_movements WHERE product_id = 'prod-demo-butter-chicken' ORDER BY id DESC LIMIT 1`).
		Scan(&delta, &kind, &refType, &refID, &after, &actor); err != nil {
		t.Fatal(err)
	}
	if delta != -2 || kind != "sale" || refType != "order_item" || after != 8 || refID == "" || actor == "" {
		t.Fatalf("movement = delta %v kind %q ref %q/%q after %v actor %q", delta, kind, refType, refID, after, actor)
	}
	var itemID string
	if err := db.QueryRow(`SELECT CAST(id AS TEXT) FROM order_items WHERE order_id = ? LIMIT 1`, created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if refID != itemID {
		t.Fatalf("reference_id = %q, want order item %q", refID, itemID)
	}

	if _, err := CreateOrder(CreateOrderInput{
		TableID:      "tbl-1c27b5d3",
		OrderType:    "dine_in",
		Subtotal:     3200,
		Total:        3200,
		PayableTotal: 3200,
		Items:        []OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320, Quantity: 20, Subtotal: 6400, Total: 6400, TaxBreakdownJSON: "[]", TaxType: "none"}},
	}); err == nil || !strings.Contains(err.Error(), "Insufficient stock") {
		t.Fatalf("expected insufficient stock error, got %v", err)
	}
	var orders int
	if err := db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&orders); err != nil {
		t.Fatal(err)
	}
	if orders != ordersBefore+1 {
		t.Fatalf("failed order rolled back, orders = %d, want %d", orders, ordersBefore+1)
	}
}
