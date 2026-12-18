package pos

import (
	"database/sql"
	"testing"
)

func reconcileOrderItems(t *testing.T, dbFile string) (int64, int64) {
	t.Helper()
	created, err := CreateOrder(CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 120, Total: 120, PayableTotal: 120,
		Items: []OrderItemInput{
			{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 60, Quantity: 1, Subtotal: 60, Total: 60, TaxBreakdownJSON: "[]", TaxType: "none"},
			{ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 60, Quantity: 1, Subtotal: 60, Total: 60, TaxBreakdownJSON: "[]", TaxType: "none"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return created.OrderID, created.BillID
}

// FloCafe main/routes/orders.ts:3453: adding items to an open order reconciles
// the parent order status in the add-items transaction.
func TestSendToKitchenReconcilesOrderStatus(t *testing.T) {
	dbFile := copyDB(t)
	addr, _ := fakePrinter(t, 2)
	saveKOTSettings(t, addr, true, false)

	first, err := SendToKitchen(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}}}, "tbl-1c27b5d3", "1", 0)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE orders SET status = 'served', served_at = '2026-01-01 00:00:00' WHERE id = ?`, first.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_items SET status = 'served' WHERE order_id = ?`, first.OrderID); err != nil {
		t.Fatal(err)
	}

	if _, err := SendToKitchen(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-cola", Quantity: 1}}}, "tbl-1c27b5d3", "1", first.OrderID); err != nil {
		t.Fatal(err)
	}
	// One served item and one new pending item derive preparing
	// (FloCafe shared/order-item-status.ts:45-83).
	var status string
	var served sql.NullString
	var cooking sql.NullString
	if err := db.QueryRow(`SELECT status, served_at, cooking_started_at FROM orders WHERE id = ?`, first.OrderID).
		Scan(&status, &served, &cooking); err != nil {
		t.Fatal(err)
	}
	if status != "preparing" {
		t.Fatalf("order status after adding an item = %q, want preparing", status)
	}
	if served.Valid || !cooking.Valid {
		t.Fatalf("timestamps after adding an item: served_at=%v cooking_started_at=%v", served, cooking)
	}
}

// FloCafe main/routes/orders.ts:6758-6760: cancel or void of an item reconciles
// the parent order status unless the order was cancelled.
func TestRemoveOrderItemReconcilesOrderStatus(t *testing.T) {
	t.Run("cancel", func(t *testing.T) {
		dbFile := copyDB(t)
		orderID, _ := reconcileOrderItems(t, dbFile)
		db, err := sql.Open("sqlite3", "file:"+dbFile)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		rows, err := db.Query(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		rows.Close()
		if _, err := db.Exec(`UPDATE order_items SET status = 'ready' WHERE id = ?`, ids[0]); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE orders SET status = 'preparing' WHERE id = ?`, orderID); err != nil {
			t.Fatal(err)
		}
		res, err := RemoveOrderItem(gapOwnerID(t, dbFile), orderID, ids[1], "customer changed mind", "", "")
		if err != nil {
			t.Fatal(err)
		}
		var status string
		var ready sql.NullString
		if err := db.QueryRow(`SELECT status, ready_at FROM orders WHERE id = ?`, orderID).Scan(&status, &ready); err != nil {
			t.Fatal(err)
		}
		// The one remaining item is ready, so the order turns ready.
		if status != "ready" || !ready.Valid || res.Status != "ready" {
			t.Fatalf("order status after cancel = %q (result %q), ready_at=%v; want ready", status, res.Status, ready)
		}
	})

	t.Run("void", func(t *testing.T) {
		dbFile := copyDB(t)
		orderID, _ := reconcileOrderItems(t, dbFile)
		db, err := sql.Open("sqlite3", "file:"+dbFile)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		mgr := goldenManager(t, db)
		rows, err := db.Query(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, id)
		}
		rows.Close()
		if _, err := db.Exec(`UPDATE order_items SET status = 'ready' WHERE id = ?`, ids[0]); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE order_items SET status = 'preparing' WHERE id = ?`, ids[1]); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE orders SET status = 'preparing' WHERE id = ?`, orderID); err != nil {
			t.Fatal(err)
		}
		if _, err := RemoveOrderItem(gapOwnerID(t, dbFile), orderID, ids[1], "spilled", mgr, "1234"); err != nil {
			t.Fatal(err)
		}
		var status string
		if err := db.QueryRow(`SELECT status FROM orders WHERE id = ?`, orderID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != "ready" {
			t.Fatalf("order status after void = %q, want ready", status)
		}
	})
}

// FloCafe main/routes/orders.ts:6688-6711: cancelling the last active item
// cancels the order and frees its table.
func TestCancelLastItemFreesTable(t *testing.T) {
	dbFile := copyDB(t)
	created, err := CreateOrder(CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 60, Total: 60, PayableTotal: 60,
		Items: []OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken",
			UnitPrice: 60, Quantity: 1, Subtotal: 60, Total: 60, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE tables SET status = 'occupied' WHERE id = 'tbl-1c27b5d3'`); err != nil {
		t.Fatal(err)
	}
	itemID := gapItemID(t, dbFile, created.OrderID)
	if _, err := RemoveOrderItem(gapOwnerID(t, dbFile), created.OrderID, itemID, "customer left", "", ""); err != nil {
		t.Fatal(err)
	}
	var orderStatus, tableStatus string
	if err := db.QueryRow(`SELECT status FROM orders WHERE id = ?`, created.OrderID).Scan(&orderStatus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT status FROM tables WHERE id = 'tbl-1c27b5d3'`).Scan(&tableStatus); err != nil {
		t.Fatal(err)
	}
	if orderStatus != "cancelled" || tableStatus != "available" {
		t.Fatalf("after cancelling the last item: order=%q table=%q, want cancelled and available", orderStatus, tableStatus)
	}
}
