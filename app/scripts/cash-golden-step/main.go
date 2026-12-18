// Opens or closes one cash session on the 1-year DB copy and records the MVP
// expected cash for comparison with FloCafe's GET /api/cash-sessions/current.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"app/cashsessions"
	"app/pos"
	"app/refunds"
	"app/store"
)

const pinHash = "$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC"

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	mode, path := os.Args[1], os.Args[2]
	db, err := store.Open()
	must(err)
	defer db.Close()
	var ownerID string
	must(db.QueryRow(`SELECT id FROM users WHERE role = 'owner' AND is_active = 1 ORDER BY id LIMIT 1`).Scan(&ownerID))
	if mode == "open" {
		// Give the copy's owner a known PIN so the refund approver check can run.
		_, err = db.Exec(`UPDATE users SET pin_hash = ? WHERE id = ?`, pinHash, ownerID)
		must(err)
		var tableID, tableNumber, productID string
		must(db.QueryRow(`SELECT id, number FROM tables ORDER BY id LIMIT 1`).Scan(&tableID, &tableNumber))
		must(db.QueryRow(`SELECT id FROM products WHERE is_active = 1 ORDER BY id LIMIT 1`).Scan(&productID))
		// A product with active variants needs one (main/services/product-variants.ts:132).
		variantID := ""
		var hasVariantTable int
		if db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'product_variants'`).Scan(&hasVariantTable) == nil && hasVariantTable > 0 {
			var v sql.NullString
			_ = db.QueryRow(`SELECT id FROM product_variants WHERE product_id = ? AND is_active = 1
				ORDER BY sort_order, name LIMIT 1`, productID).Scan(&v)
			variantID = v.String
		}
		_, err = db.Exec(`DELETE FROM cash_sessions WHERE status = 'open'`)
		must(err)
		// Start with a clean business date so no stale daily closure blocks opening.
		_, err = db.Exec(`DELETE FROM cash_closures WHERE scope = 'day'`)
		must(err)
		_, err = db.Exec(`DELETE FROM cash_drawer_movements WHERE movement_type = 'opening_float' AND voided_at IS NULL`)
		must(err)
		sess, err := cashsessions.Open(ownerID, 50000)
		must(err)
		order, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
			Items: []pos.QuoteItem{{ProductID: productID, Quantity: 1, VariantID: variantID}}, OrderType: "takeaway",
		}, tableID, tableNumber)
		must(err)
		bill, err := pos.GenerateBill(ownerID, order.OrderID)
		must(err)
		_, err = pos.PayBillAs(ownerID, bill.BillID, 1e9)
		must(err)
		_, err = refunds.Create(ownerID, refunds.Input{
			BillID: bill.BillID, Amount: 1, Method: "cash", Reason: "cash golden", ApproverID: ownerID, Pin: "1234",
		})
		must(err)
		current, err := cashsessions.Current(ownerID, 0)
		must(err)
		raw, _ := json.Marshal(map[string]any{"sessionId": sess.ID, "expectedCashCents": current.ExpectedCashCents})
		must(os.WriteFile(path, raw, 0o644))
		fmt.Println(string(raw))
		return
	}
	// close: read the expected value from the step file and close the session.
	raw, err := os.ReadFile(path)
	must(err)
	var step struct {
		SessionID         int64 `json:"sessionId"`
		ExpectedCashCents int64 `json:"expectedCashCents"`
	}
	must(json.Unmarshal(raw, &step))
	res, err := cashsessions.Close(ownerID, step.SessionID, step.ExpectedCashCents, "cash golden")
	must(err)
	fmt.Println("closed session", res.SessionID, "expected", strconv.FormatInt(res.ExpectedCashCents, 10), "variance", res.VarianceCents)
	_ = sql.ErrNoRows
}
