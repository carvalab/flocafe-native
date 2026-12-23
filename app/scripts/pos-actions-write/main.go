// Runs the MVP order actions (discount, cancel, void, refund) and an open cash
// session on a DB copy, then records the rows for the FloCafe route reader.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"app/cashsessions"
	"app/flows"
	"app/machine"
	"app/pos"
	"app/refunds"
	"app/store"
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// kdsMove runs one KDS item event through the item machine, the way FloCafe's
// KDS routes do. The script acts as the owner, who has kitchen.status.update
// (FloCafe shared/permissions.ts:378). The item flow returns no effects here.
func kdsMove(db *sql.DB, itemID int64, event string) error {
	ctx := flows.ItemCtx{CanKitchenUpdate: true, RequiresKitchen: true, ParentReleased: true}
	// requires_kitchen and release_status come from newer FloCafe migrations.
	// An absent column means a kitchen item (FloCafe main/routes/kds.ts:643) and
	// a released order (FloCafe main/db.ts:12547).
	var kitchen, released int
	if db.QueryRow(`SELECT COALESCE(requires_kitchen, 1) FROM order_items WHERE id = ?`, itemID).Scan(&kitchen) == nil {
		ctx.RequiresKitchen = kitchen != 0
	}
	if db.QueryRow(`SELECT COALESCE(release_status, 'released') = 'released' FROM orders
		WHERE id = (SELECT order_id FROM order_items WHERE id = ?)`, itemID).Scan(&released) == nil {
		ctx.ParentReleased = released != 0
	}
	_, _, err := flows.Move(context.Background(), db, flows.ItemFlow, itemID, ctx, machine.Event{Name: event})
	return err
}

func main() {
	outPath := os.Args[1]
	db, err := store.Open()
	must(err)
	defer db.Close()
	var ownerID string
	must(db.QueryRow(`SELECT id FROM users WHERE role = 'owner' AND is_active = 1 AND pin_hash IS NOT NULL LIMIT 1`).Scan(&ownerID))
	var tableID, tableNumber string
	must(db.QueryRow(`SELECT id, number FROM tables ORDER BY id LIMIT 1`).Scan(&tableID, &tableNumber))
	var prodA, prodB string
	must(db.QueryRow(`SELECT id FROM products WHERE is_active = 1 ORDER BY price DESC LIMIT 1`).Scan(&prodA))
	must(db.QueryRow(`SELECT id FROM products WHERE is_active = 1 AND id <> ? ORDER BY id LIMIT 1`, prodA).Scan(&prodB))

	// Order 1: two items, order discount 10%, then cancel the first item.
	o1, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: prodA, Quantity: 2}, {ProductID: prodB, Quantity: 1}},
		OrderType: "dine_in",
	}, tableID, tableNumber)
	must(err)
	bill1, err := pos.GenerateBill(ownerID, o1.OrderID)
	must(err)
	_, err = pos.ApplyOrderDiscount(ownerID, o1.OrderID, "percentage", 10, "roundtrip", "", "", false)
	must(err)
	var item1 int64
	must(db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, o1.OrderID).Scan(&item1))
	_, err = pos.RemoveOrderItem(ownerID, o1.OrderID, item1, "roundtrip", "", "")
	must(err)

	// Order 2: one item voided in progress with the owner PIN.
	o2, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items: []pos.QuoteItem{{ProductID: prodA, Quantity: 1}}, OrderType: "dine_in",
	}, tableID, tableNumber)
	must(err)
	bill2, err := pos.GenerateBill(ownerID, o2.OrderID)
	must(err)
	var item2 int64
	must(db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, o2.OrderID).Scan(&item2))
	must(kdsMove(db, item2, "start_preparing"))
	_, err = pos.RemoveOrderItem(ownerID, o2.OrderID, item2, "void roundtrip", ownerID, "1234")
	must(err)

	// Order 3: paid cash bill with a partial cash refund.
	o3, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items: []pos.QuoteItem{{ProductID: prodB, Quantity: 2}}, OrderType: "dine_in",
	}, tableID, tableNumber)
	must(err)
	bill3, err := pos.GenerateBill(ownerID, o3.OrderID)
	must(err)
	_, err = pos.PayBillAs(ownerID, bill3.BillID, 100000)
	must(err)
	r1, err := refunds.Create(ownerID, refunds.Input{
		BillID: bill3.BillID, Amount: 50, Method: "cash", Reason: "roundtrip partial", ApproverID: ownerID, Pin: "1234",
	})
	must(err)

	// Order 4: paid cash bill with a full item refund.
	o4, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items: []pos.QuoteItem{{ProductID: prodB, Quantity: 1}}, OrderType: "dine_in",
	}, tableID, tableNumber)
	must(err)
	bill4, err := pos.GenerateBill(ownerID, o4.OrderID)
	must(err)
	_, err = pos.PayBillAs(ownerID, bill4.BillID, 100000)
	must(err)
	var item4 int64
	must(db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, o4.OrderID).Scan(&item4))
	must(kdsMove(db, item4, "serve"))
	r2, err := refunds.Create(ownerID, refunds.Input{
		BillID: bill4.BillID, OrderItemID: item4, Method: "cash", Reason: "roundtrip item", ApproverID: ownerID, Pin: "1234",
	})
	must(err)

	// Open a cash session, take one cash sale and one cash refund inside it.
	sess, err := cashsessions.Open(ownerID, 100000)
	must(err)
	o5, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items: []pos.QuoteItem{{ProductID: prodB, Quantity: 3}}, OrderType: "dine_in",
	}, tableID, tableNumber)
	must(err)
	bill5, err := pos.GenerateBill(ownerID, o5.OrderID)
	must(err)
	_, err = pos.PayBillAs(ownerID, bill5.BillID, 100000)
	must(err)
	r3, err := refunds.Create(ownerID, refunds.Input{
		BillID: bill5.BillID, Amount: 100, Method: "cash", Reason: "roundtrip session refund", ApproverID: ownerID, Pin: "1234",
	})
	must(err)
	current, err := cashsessions.Current(ownerID, 0)
	must(err)

	orderRow := func(id int64) map[string]any {
		var subtotal, tax, disc, dval, total float64
		var dtype, reason, status string
		must(db.QueryRow(`SELECT COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0),
			COALESCE(discount_type,''), COALESCE(discount_value,0), COALESCE(discount_reason,''),
			COALESCE(total,0), COALESCE(status,'') FROM orders WHERE id = ?`, id).
			Scan(&subtotal, &tax, &disc, &dtype, &dval, &reason, &total, &status))
		rows, err := db.Query(`SELECT id, COALESCE(status,''), COALESCE(total,0) FROM order_items WHERE order_id = ? ORDER BY id`, id)
		must(err)
		defer rows.Close()
		items := []map[string]any{}
		for rows.Next() {
			var iid int64
			var st string
			var t float64
			must(rows.Scan(&iid, &st, &t))
			items = append(items, map[string]any{"id": iid, "status": st, "total": t})
		}
		return map[string]any{"id": id, "subtotal": subtotal, "taxAmount": tax, "discountAmount": disc,
			"discountType": dtype, "discountValue": dval, "discountReason": reason, "total": total,
			"status": status, "items": items}
	}
	billRow := func(id int64) map[string]any {
		var subtotal, tax, disc, dval, total, balance, paid float64
		var dtype, pstatus string
		must(db.QueryRow(`SELECT COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0),
			COALESCE(discount_type,''), COALESCE(discount_value,0), COALESCE(total,0), COALESCE(balance,0),
			COALESCE(paid_amount,0), COALESCE(payment_status,'') FROM bills WHERE id = ?`, id).
			Scan(&subtotal, &tax, &disc, &dtype, &dval, &total, &balance, &paid, &pstatus))
		return map[string]any{"id": id, "subtotal": subtotal, "taxAmount": tax, "discountAmount": disc,
			"discountType": dtype, "discountValue": dval, "total": total, "balance": balance,
			"paidAmount": paid, "paymentStatus": pstatus}
	}
	refundRow := func(id int64) map[string]any {
		var billID int64
		var itemID, sessionID sql.NullInt64
		var cents int64
		var method, reason, approvedBy, createdBy, createdAt string
		must(db.QueryRow(`SELECT bill_id, order_item_id, amount_cents, method, COALESCE(reason,''),
			approved_by, created_by, created_at, cash_session_id FROM refunds WHERE id = ?`, id).
			Scan(&billID, &itemID, &cents, &method, &reason, &approvedBy, &createdBy, &createdAt, &sessionID))
		var itemVal any
		if itemID.Valid {
			itemVal = itemID.Int64
		}
		var sessionVal any
		if sessionID.Valid {
			sessionVal = sessionID.Int64
		}
		return map[string]any{"id": id, "billId": billID, "orderItemId": itemVal, "amountCents": cents,
			"method": method, "reason": reason, "approvedBy": approvedBy, "createdBy": createdBy,
			"createdAt": createdAt, "cashSessionId": sessionVal}
	}
	out := map[string]any{
		"ownerId": ownerID,
		"order1":  orderRow(o1.OrderID), "bill1": billRow(bill1.BillID),
		"order2": orderRow(o2.OrderID), "bill2": billRow(bill2.BillID),
		"order3": orderRow(o3.OrderID), "bill3": billRow(bill3.BillID), "refund1": refundRow(r1.Refund.ID),
		"order4": orderRow(o4.OrderID), "bill4": billRow(bill4.BillID), "refund2": refundRow(r2.Refund.ID),
		"order5": orderRow(o5.OrderID), "bill5": billRow(bill5.BillID), "refund3": refundRow(r3.Refund.ID),
		"session": map[string]any{"id": sess.ID, "openingFloatCents": sess.OpeningFloatCents,
			"expectedCashCents": current.ExpectedCashCents},
	}
	raw, err := json.MarshalIndent(out, "", "  ")
	must(err)
	must(os.WriteFile(outPath, raw, 0o644))
	fmt.Println(string(raw))
}
