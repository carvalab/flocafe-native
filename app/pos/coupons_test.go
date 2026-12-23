package pos

import (
	"database/sql"
	"strings"
	"testing"

	"app/internal/testdb"
	"app/store"
)

// FloCafe tests/coupons.test.ts: an edited order keeps its coupon under the terms
// it was given (main/services/coupons.ts keepOrderCoupon), or loses it.
const (
	couponOwner  = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	couponPaneer = "prod-demo-paneer-tikka" // 250
	couponCola   = "prod-demo-cola"         // 60
)

func couponDB(t *testing.T) *sql.DB {
	t.Helper()
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// couponOrder saves an unpaid order with its bill and puts a 20% coupon on it
// (minimum 500, at most 80), as main/services/coupons.ts reserveCoupon does.
func couponOrder(t *testing.T, db *sql.DB, lines ...QuoteItem) int64 {
	t.Helper()
	id := plainOrder(t, lines...)
	for _, q := range []string{
		`INSERT INTO coupons (id, name, discount_type, value, max_discount, min_subtotal, created_at, updated_at)
			VALUES ('c1', 'Welcome', 'percentage', 20, 80, 500, '2026-01-01', '2026-01-01')`,
		`INSERT INTO coupon_codes (id, coupon_id, code, created_at) VALUES ('cc1', 'c1', 'WELCOME', '2026-01-01')`,
	} {
		mustExec(t, db, q)
	}
	mustExec(t, db, `INSERT INTO coupon_redemptions (id, coupon_id, code_id, code, order_id, discount_type,
		value, max_discount, min_subtotal, applied_by, applied_at)
		VALUES ('r1', 'c1', 'cc1', 'WELCOME', ?, 'percentage', 20, 80, 500, ?, '2026-01-01')`, id, couponOwner)
	for table, key := range map[string]string{"orders": "id", "bills": "order_id"} {
		mustExec(t, db, "UPDATE "+table+" SET coupon_code = 'WELCOME', discount_type = 'percentage', discount_value = 20,"+
			" discount_amount = 80, total = total - 80 WHERE "+key+" = ?", id)
	}
	return id
}

func plainOrder(t *testing.T, lines ...QuoteItem) int64 {
	t.Helper()
	started, err := StartOrder(QuoteInput{OrderType: "takeaway", Items: lines}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateBill(couponOwner, started.OrderID); err != nil {
		t.Fatal(err)
	}
	return started.OrderID
}

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

type couponState struct {
	code, dtype            string
	discount, total        float64
	billCode               string
	billDiscount, billBase float64
	released               string
}

func readCoupon(t *testing.T, db *sql.DB, orderID int64) couponState {
	t.Helper()
	var s couponState
	if err := db.QueryRow(`SELECT COALESCE(coupon_code,''), COALESCE(discount_type,''), COALESCE(discount_amount,0),
		COALESCE(total,0) FROM orders WHERE id = ?`, orderID).Scan(&s.code, &s.dtype, &s.discount, &s.total); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COALESCE(coupon_code,''), COALESCE(discount_amount,0), COALESCE(total,0)
		FROM bills WHERE order_id = ? ORDER BY id LIMIT 1`, orderID).Scan(&s.billCode, &s.billDiscount, &s.billBase); err != nil {
		t.Fatal(err)
	}
	_ = db.QueryRow(`SELECT COALESCE(release_reason,'') FROM coupon_redemptions WHERE order_id = ?`, orderID).Scan(&s.released)
	return s
}

func wantCoupon(t *testing.T, got, want couponState) {
	t.Helper()
	if got != want {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

var keptOn560 = couponState{code: "WELCOME", dtype: "percentage", discount: 80, total: 480,
	billCode: "WELCOME", billDiscount: 80, billBase: 480}

func itemID(t *testing.T, db *sql.DB, orderID int64, product string) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? AND product_id = ?`, orderID, product).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func addCola(t *testing.T, orderID int64) {
	t.Helper()
	if _, err := SendToKitchen(QuoteInput{OrderType: "takeaway", Items: []QuoteItem{{ProductID: couponCola, Quantity: 1}}},
		"", "", orderID); err != nil {
		t.Fatal(err)
	}
}

func TestCouponStaysWhenItemsAreAdded(t *testing.T) {
	db := couponDB(t)
	id := couponOrder(t, db, QuoteItem{ProductID: couponPaneer, Quantity: 2})
	addCola(t, id)
	wantCoupon(t, readCoupon(t, db, id), keptOn560)
}

func TestManualDiscountStaysWhenItemsAreAdded(t *testing.T) {
	db := couponDB(t)
	id := plainOrder(t, QuoteItem{ProductID: couponPaneer, Quantity: 2})
	if _, err := ApplyOrderDiscount(couponOwner, id, "percentage", 10, "regular", "", "", false); err != nil {
		t.Fatal(err)
	}
	addCola(t, id)
	wantCoupon(t, readCoupon(t, db, id), couponState{dtype: "percentage", discount: 56, total: 504,
		billDiscount: 56, billBase: 504})
}

func TestCouponDroppedWhenItemsLeaveItBelowMinimum(t *testing.T) {
	db := couponDB(t)
	id := couponOrder(t, db, QuoteItem{ProductID: couponPaneer, Quantity: 2}, QuoteItem{ProductID: couponCola, Quantity: 1})
	// The line with its own discount no longer counts towards the minimum.
	if _, err := ApplyItemDiscount(couponOwner, id, itemID(t, db, id, couponPaneer), "percentage", 10, "", ""); err != nil {
		t.Fatal(err)
	}
	wantCoupon(t, readCoupon(t, db, id), couponState{total: 510, billBase: 510, released: "below_minimum"})
	var actor, details string
	if err := db.QueryRow(`SELECT actor_user_id, details_json FROM order_audit_log
		WHERE order_id = ? AND action = 'coupon_removed'`, id).Scan(&actor, &details); err != nil {
		t.Fatal(err)
	}
	if actor != couponOwner || details != `{"code":"WELCOME","reason":"below_minimum"}` {
		t.Fatalf("audit = %s %s", actor, details)
	}
}

func TestCouponDroppedWhenLastItemIsCancelled(t *testing.T) {
	db := couponDB(t)
	id := couponOrder(t, db, QuoteItem{ProductID: couponPaneer, Quantity: 2})
	if _, err := RemoveOrderItem(couponOwner, id, itemID(t, db, id, couponPaneer), "", "", ""); err != nil {
		t.Fatal(err)
	}
	wantCoupon(t, readCoupon(t, db, id), couponState{released: "below_minimum"})
}

func TestManualDiscountNeverSitsOnACoupon(t *testing.T) {
	db := couponDB(t)
	id := couponOrder(t, db, QuoteItem{ProductID: couponPaneer, Quantity: 2}, QuoteItem{ProductID: couponCola, Quantity: 1})
	_, err := ApplyOrderDiscount(couponOwner, id, "percentage", 10, "", "", "", false)
	want := "This order has a coupon. Confirm before replacing it with a manual discount."
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
	wantCoupon(t, readCoupon(t, db, id), keptOn560)
	// FloCafe: a zero discount takes the coupon off (main/services/coupons.ts clearCouponForManualDiscount).
	if _, err := ApplyOrderDiscount(couponOwner, id, "percentage", 0, "", "", "", false); err != nil {
		t.Fatal(err)
	}
	wantCoupon(t, readCoupon(t, db, id), couponState{total: 560, billBase: 560, released: "removed"})
}

// The cashier confirmed: FloCafe releases the coupon as replaced, then discounts.
func TestConfirmedManualDiscountReplacesTheCoupon(t *testing.T) {
	db := couponDB(t)
	id := couponOrder(t, db, QuoteItem{ProductID: couponPaneer, Quantity: 2}, QuoteItem{ProductID: couponCola, Quantity: 1})
	if _, err := ApplyOrderDiscount(couponOwner, id, "percentage", 10, "", "", "", true); err != nil {
		t.Fatal(err)
	}
	wantCoupon(t, readCoupon(t, db, id), couponState{dtype: "percentage", discount: 56, total: 504,
		billDiscount: 56, billBase: 504, released: "replaced"})
}

func TestGeneratedBillCarriesTheCoupon(t *testing.T) {
	db := couponDB(t)
	id := couponOrder(t, db, QuoteItem{ProductID: couponPaneer, Quantity: 2}, QuoteItem{ProductID: couponCola, Quantity: 1})
	mustExec(t, db, `DELETE FROM bills WHERE order_id = ?`, id)
	if _, err := GenerateBill(couponOwner, id); err != nil {
		t.Fatal(err)
	}
	wantCoupon(t, readCoupon(t, db, id), keptOn560)
}

// FloCafe prints the code next to the discount (shared/print/coupon-label.ts).
func TestTicketNamesTheCoupon(t *testing.T) {
	db := couponDB(t)
	id := couponOrder(t, db, QuoteItem{ProductID: couponPaneer, Quantity: 2})
	var billID int64
	if err := db.QueryRow(`SELECT id FROM bills WHERE order_id = ?`, id).Scan(&billID); err != nil {
		t.Fatal(err)
	}
	_, data, err := TicketBytes(billID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Discount (WELCOME)") {
		t.Errorf("ticket does not name the coupon:\n%s", data)
	}
}
