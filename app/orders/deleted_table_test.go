package orders

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"app/internal/testdb"
	"app/pos"
)

// Deleting a table in FloCafe saves its name on the order, so its history and
// its tickets keep the name (main/services/order-table-name.ts:6-13).
func TestOrdersOfADeletedTableKeepItsName(t *testing.T) {
	dbFile := testdb.Copy(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 40, Total: 40, PayableTotal: 40,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 40, Quantity: 1, Subtotal: 40, Total: 40}},
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile+"?_pragma=foreign_keys(0)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE orders SET table_name = 'Patio 9' WHERE id = ?`, created.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM tables WHERE id = 'tbl-1c27b5d3'`); err != nil {
		t.Fatal(err)
	}
	page, err := List(Filter{})
	if err != nil || len(page.Orders) != 1 || page.Orders[0].TableName != "Patio 9" {
		t.Errorf("list = %+v, %v", page.Orders, err)
	}
	if d, err := Detail(created.OrderID); err != nil || d.TableName != "Patio 9" {
		t.Errorf("detail table = %q, %v", d.TableName, err)
	}
	kot, err := pos.PrintKOT(created.OrderID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(kot.Path); err != nil || !strings.Contains(string(b), "Patio 9") {
		t.Errorf("kitchen ticket has no table name: %v\n%s", err, b)
	}
	if _, b, err := pos.TicketBytes(created.BillID); err != nil || !strings.Contains(string(b), "Patio 9") {
		t.Errorf("bill has no table name: %v\n%s", err, b)
	}
}
