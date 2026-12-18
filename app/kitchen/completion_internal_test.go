package kitchen

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"app/internal/testdb"

	_ "github.com/ncruces/go-sqlite3/driver"
)

func seedOrder(t *testing.T, db *sql.DB, release string) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO orders (order_number, type, status, total) VALUES ('C-1', 'takeaway', 'served', 30)`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	sc := readSchema(db)
	if sc.releaseStatus {
		if _, err := db.Exec(`UPDATE orders SET release_status = ? WHERE id = ?`, release, orderID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, total, status)
		VALUES (?, 'p1', 'Steak', 30, 1, 30, 30, 'served')`, orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
		VALUES ('BC-1', ?, 30, 30, 30, 0, 'paid')`, orderID); err != nil {
		t.Fatal(err)
	}
	return orderID
}

// FloCafe main/db.ts:12681-12682: a scheduled order that is not released does
// not close.
func TestCompleteSettledNeedsReleasedOrder(t *testing.T) {
	testdb.Copy(t)
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sc := readSchema(db)
	orderID := seedOrder(t, db, "scheduled")
	if sc.releaseStatus {
		// A DB without orders.release_status treats every order as released
		// (FloCafe main/db.ts:12539).
		tx, err := db.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		changed, err := completeSettledReleasedOrderIfServed(tx, sc, orderID, "2026-12-17 12:00:00")
		if err != nil {
			_ = tx.Rollback()
			t.Fatal(err)
		}
		if changed {
			t.Fatalf("scheduled order closed")
		}
		_ = tx.Rollback()
		if _, err := db.Exec(`UPDATE orders SET release_status = 'released' WHERE id = ?`, orderID); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := completeSettledReleasedOrderIfServed(tx, sc, orderID, "2026-12-17 12:00:00")
	if err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatalf("released, paid, served order did not close")
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM orders WHERE id = ?`, orderID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("status = %q, want completed", status)
	}
}
