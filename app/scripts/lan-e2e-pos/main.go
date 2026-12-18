// Command lan-e2e-pos is the headless POS step of scripts/lan-e2e.sh. "pay"
// pays the order's bill through the same function the Pay screen calls
// (pos.PayBillWithMethodAs, screens/Pos.tsx:324). "read" prints the MVP order
// and bill for FloCafe's own code to compare.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"app/orders"
	"app/pos"
	"app/store"
)

type addonRow struct {
	ItemID  int64   `json:"itemID"`
	AddonID string  `json:"addonID"`
	Name    string  `json:"name"`
	Price   float64 `json:"price"`
	Qty     int     `json:"quantity"`
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write(v any) {
	raw, err := json.MarshalIndent(v, "", "  ")
	must(err)
	fmt.Println(string(raw))
}

func addonRows(db *sql.DB, orderID int64) ([]addonRow, error) {
	rows, err := db.Query(`SELECT oi.id, COALESCE(oia.addon_id, ''), COALESCE(oia.addon_name, ''),
		COALESCE(oia.price, 0), COALESCE(oia.quantity, 1)
		FROM order_item_addons oia JOIN order_items oi ON oi.id = oia.order_item_id
		WHERE oi.order_id = ? ORDER BY oia.id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []addonRow{}
	for rows.Next() {
		var a addonRow
		if err := rows.Scan(&a.ItemID, &a.AddonID, &a.Name, &a.Price, &a.Qty); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: lan-e2e-pos pay|read <actorID> <orderID>")
		os.Exit(2)
	}
	mode, actor := os.Args[1], os.Args[2]
	orderID, err := strconv.ParseInt(os.Args[3], 10, 64)
	must(err)
	db, err := store.Open()
	must(err)
	defer db.Close()
	var billID int64
	var total float64
	err = db.QueryRow(`SELECT id, COALESCE(total, 0) FROM bills WHERE order_id = ? ORDER BY id LIMIT 1`,
		orderID).Scan(&billID, &total)
	if err == sql.ErrNoRows {
		// The waiter's open order has no bill until the POS generates it
		// (FloCafe main/routes/bills.ts:761).
		generated, gerr := pos.GenerateBill(actor, orderID)
		must(gerr)
		billID, total = generated.BillID, generated.Total
	} else {
		must(err)
	}
	switch mode {
	case "pay":
		paid, err := pos.PayBillWithMethodAs(actor, billID, "cash", 0, total)
		must(err)
		write(paid)
	case "read":
		detail, err := orders.DetailAs(actor, orderID)
		must(err)
		bill, err := pos.GetBillAs(actor, billID)
		must(err)
		addons, err := addonRows(db, orderID)
		must(err)
		write(map[string]any{"detail": detail, "bill": bill, "addons": addons})
	default:
		fmt.Fprintln(os.Stderr, "mode must be pay or read")
		os.Exit(2)
	}
}
