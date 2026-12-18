package pos

import (
	"database/sql"
	"testing"
)

// FloCafe main/routes/orders.ts:2863-2867 writes occupied for a dine-in order
// on a table, and leaves the table alone for a takeaway order.
func TestCreateOrderOccupiesTableForDineIn(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tableID := "tbl-1c27b5d3"
	if _, err := db.Exec(`UPDATE tables SET status = 'available' WHERE id = ?`, tableID); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateOrder(CreateOrderInput{TableID: tableID, OrderType: "takeaway", Items: []OrderItemInput{}}); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM tables WHERE id = ?`, tableID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "available" {
		t.Fatalf("takeaway status = %q, want available", status)
	}
	if _, err := CreateOrder(CreateOrderInput{TableID: tableID, OrderType: "dine_in", Items: []OrderItemInput{}}); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT status FROM tables WHERE id = ?`, tableID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "occupied" {
		t.Fatalf("dine-in status = %q, want occupied", status)
	}
}
