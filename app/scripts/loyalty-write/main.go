// Command loyalty-write prepares the loyalty round-trip DB and runs the MVP
// payment path. Used by scripts/loyalty-roundtrip.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/pos"
	"app/store"
)

type ledgerRow struct {
	CustomerID  string  `json:"customer_id"`
	BillID      *int64  `json:"bill_id"`
	Type        string  `json:"type"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
}

type output struct {
	CashBillID   int64       `json:"cashBillId"`
	WalletBillID int64       `json:"walletBillId"`
	CashEarned   float64     `json:"cashEarned"`
	WalletEarned float64     `json:"walletEarned"`
	CashStatus   string      `json:"cashStatus"`
	WalletStatus string      `json:"walletStatus"`
	Ledger       []ledgerRow `json:"ledger"`
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func prep() {
	db, err := store.Open()
	if err != nil {
		fail(err)
	}
	defer db.Close()
	now := "2026-12-18 10:00:00"
	stmts := []string{
		`UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`,
		`UPDATE settings SET value = '5' WHERE key = 'global_cashback_percent'`,
		`UPDATE products SET cb_percent = 10 WHERE id = 'prod-demo-paneer-tikka'`,
		`UPDATE products SET cb_percent = NULL WHERE id = 'prod-demo-chicken-wings'`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			fail(err)
		}
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO customers (id, name, is_active, created_at, updated_at)
		VALUES ('cust-loy-rt', 'Loyalty Roundtrip', 1, ?, ?)`, now, now); err != nil {
		fail(err)
	}
	if _, err := db.Exec(`INSERT INTO loyalty_ledger (customer_id, bill_id, type, amount, description, created_at, updated_at)
		VALUES ('cust-loy-rt', NULL, 'credit', 200, 'Opening', ?, ?)`, now, now); err != nil {
		fail(err)
	}
	type billSpec struct {
		orderNumber, billNumber        string
		orderSubtotal, discount, total float64
		itemSubtotal, itemTotal        float64
		secondItem                     bool
	}
	specs := []billSpec{
		{"ORD-LOY-RT-1", "INV-LOY-RT-1", 150, 30, 120, 100, 80, true},
		{"ORD-LOY-RT-2", "INV-LOY-RT-2", 120, 0, 120, 120, 120, false},
	}
	for _, s := range specs {
		items := []pos.OrderItemInput{{
			ProductID: "prod-demo-paneer-tikka", ProductName: "Paneer Tikka",
			UnitPrice: s.itemSubtotal, Quantity: 1, Subtotal: s.itemSubtotal,
			Total: s.itemTotal, TaxBreakdownJSON: "[]", TaxType: "none",
		}}
		if s.secondItem {
			items = append(items, pos.OrderItemInput{
				ProductID: "prod-demo-chicken-wings", ProductName: "Chicken Wings",
				UnitPrice: 50, Quantity: 1, Subtotal: 50, Total: 40,
				TaxBreakdownJSON: "[]", TaxType: "none",
			})
		}
		created, err := pos.CreateOrder(pos.CreateOrderInput{
			OrderType: "takeaway", CustomerID: "cust-loy-rt",
			Subtotal: s.orderSubtotal, DiscountAmount: s.discount,
			Total: s.total, PayableTotal: s.total, Items: items,
		})
		if err != nil {
			fail(err)
		}
		if _, err := db.Exec(`UPDATE orders SET order_number = ?, subtotal = ?, discount_amount = ?, total = ? WHERE id = ?`,
			s.orderNumber, s.orderSubtotal, s.discount, s.total, created.OrderID); err != nil {
			fail(err)
		}
		if _, err := db.Exec(`UPDATE bills SET bill_number = ?, subtotal = ?, total = ?, balance = ? WHERE id = ?`,
			s.billNumber, s.total, s.total, s.total, created.BillID); err != nil {
			fail(err)
		}
	}
}

func pay(outPath string) {
	db, err := store.Open()
	if err != nil {
		fail(err)
	}
	billID := func(number string) int64 {
		var id int64
		if err := db.QueryRow(`SELECT id FROM bills WHERE bill_number = ?`, number).Scan(&id); err != nil {
			fail(err)
		}
		return id
	}
	cashID := billID("INV-LOY-RT-1")
	walletID := billID("INV-LOY-RT-2")
	out := output{CashBillID: cashID, WalletBillID: walletID}
	paid, err := pos.PayBillWithCustomer(cashID, "cash", 0, 200, "cust-loy-rt")
	if err != nil {
		fail(err)
	}
	out.CashEarned = paid.LoyaltyPointsEarned
	out.CashStatus = paid.PaymentStatus
	paid2, err := pos.PayBillWithCustomer(walletID, "wallet", 0, 0, "cust-loy-rt")
	if err != nil {
		fail(err)
	}
	out.WalletEarned = paid2.LoyaltyPointsEarned
	out.WalletStatus = paid2.PaymentStatus
	rows, err := db.Query(`SELECT customer_id, bill_id, type, amount, COALESCE(description, '')
		FROM loyalty_ledger ORDER BY id`)
	if err != nil {
		fail(err)
	}
	defer rows.Close()
	for rows.Next() {
		var r ledgerRow
		var billID *int64
		if err := rows.Scan(&r.CustomerID, &billID, &r.Type, &r.Amount, &r.Description); err != nil {
			fail(err)
		}
		r.BillID = billID
		out.Ledger = append(out.Ledger, r)
	}
	db.Close()
	raw, _ := json.MarshalIndent(out, "", "  ")
	if err := os.WriteFile(outPath, append(raw, '\n'), 0o644); err != nil {
		fail(err)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: loyalty-write prep | pay <out.json>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "prep":
		prep()
	case "pay":
		if len(os.Args) != 3 {
			os.Exit(2)
		}
		pay(os.Args[2])
	default:
		os.Exit(2)
	}
}
