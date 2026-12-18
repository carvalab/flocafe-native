package cashsessions_test

import (
	"app/internal/testdb"
	"database/sql"
	"testing"

	"app/cashsessions"
	"app/flows"
	"app/pos"
	"app/refunds"
)

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestOpenCashSaleRefundExpectedAndClose(t *testing.T) {
	dbFile := copyDB(t)
	session, err := cashsessions.Open(ownerID, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if session.OpeningFloatCents != 10000 {
		t.Fatalf("float = %d", session.OpeningFloatCents)
	}
	if _, err := cashsessions.Open(ownerID, 0); err == nil {
		t.Fatal("second open session must fail while one is open")
	}
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "takeaway", Subtotal: 100, PayableTotal: 100, Total: 100,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Dish", UnitPrice: 100, Quantity: 1, Subtotal: 100, Total: 100}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pos.PayBillAs(ownerID, created.BillID, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: created.BillID, Amount: 25, Method: "cash", Reason: "test", ApproverID: ownerID, Pin: "1234",
	}); err != nil {
		t.Fatal(err)
	}
	current, err := cashsessions.Current(ownerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if current.ExpectedCashCents != 17500 {
		t.Fatalf("expected cash = %d, want 17500", current.ExpectedCashCents)
	}
	closed, err := cashsessions.Close(ownerID, session.ID, 17500, "counted")
	if err != nil {
		t.Fatal(err)
	}
	if closed.VarianceCents != 0 || closed.ExpectedCashCents != 17500 {
		t.Fatalf("close = %+v", closed)
	}
	if _, err := cashsessions.Close(ownerID, session.ID, 0, ""); err == nil {
		t.Fatal("closing a closed shift must fail")
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var scope string
	if err := db.QueryRow(`SELECT scope FROM cash_closures WHERE id = ?`, closed.ClosureID).Scan(&scope); err != nil {
		t.Fatal(err)
	}
	if scope != "session" {
		t.Fatalf("closure scope = %q", scope)
	}
	next, err := cashsessions.Open(ownerID, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if next.ExpectedCashCents != 5000 {
		t.Fatalf("new session expected = %d, want 5000", next.ExpectedCashCents)
	}
	if _, err := cashsessions.Close(ownerID, next.ID, 5000, ""); err != nil {
		t.Fatal(err)
	}
}

// TestSessionStatusFollowsCashSessionFlow pins the states the flow writes: Open
// stores the initial state and Close stores the close target with its columns.
func TestSessionStatusFollowsCashSessionFlow(t *testing.T) {
	dbFile := copyDB(t)
	session, err := cashsessions.Open(ownerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := sessionStatus(t, dbFile, session.ID); got != flows.CashSession.Initial {
		t.Fatalf("opened status = %q, want %q", got, flows.CashSession.Initial)
	}
	closed, err := cashsessions.Close(ownerID, session.ID, 0, "counted")
	if err != nil {
		t.Fatal(err)
	}
	if got := sessionStatus(t, dbFile, session.ID); got != "closed" {
		t.Fatalf("closed status = %q, want closed", got)
	}
	_, err = cashsessions.Close(ownerID, session.ID, 0, "")
	if err == nil || err.Error() != "Shift is already closed" {
		t.Fatalf("second close err = %v, want Shift is already closed", err)
	}
	if got := sessionStatus(t, dbFile, session.ID); got != "closed" {
		t.Fatalf("status after refused close = %q, want closed", got)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var closedBy string
	var closureID int64
	if err := db.QueryRow(`SELECT closed_by, closure_id FROM cash_sessions WHERE id = ?`, session.ID).
		Scan(&closedBy, &closureID); err != nil {
		t.Fatal(err)
	}
	if closedBy != ownerID || closureID != closed.ClosureID {
		t.Fatalf("closed_by=%q closure_id=%d, want %q and %d", closedBy, closureID, ownerID, closed.ClosureID)
	}
}

func sessionStatus(t *testing.T, dbFile string, id int64) string {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status string
	if err := db.QueryRow(`SELECT status FROM cash_sessions WHERE id = ?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}
