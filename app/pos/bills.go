package pos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"app/flows"
	"app/perm"
	"app/store"
	"app/tax"

	"github.com/shopspring/decimal"
)

type GeneratedBill struct {
	BillID          int64   `json:"billID"`
	OrderID         int64   `json:"orderID"`
	BillNumber      string  `json:"billNumber"`
	Subtotal        float64 `json:"subtotal"`
	TaxAmount       float64 `json:"taxAmount"`
	DiscountAmount  float64 `json:"discountAmount"`
	ServiceCharge   float64 `json:"serviceCharge"`
	PackagingCharge float64 `json:"packagingCharge"`
	RoundOff        float64 `json:"roundOff"`
	Total           float64 `json:"total"`
	Balance         float64 `json:"balance"`
}

type generateBillOrder struct {
	id               int64
	status           string
	customerID       string
	subtotal         float64
	taxAmount        float64
	taxBreakdown     string
	taxSnapshot      string
	discountAmount   float64
	discountType     string
	discountValue    float64
	discountReason   string
	couponCode       string
	deliveryCharge   float64
	packagingCharge  float64
	serviceCharge    float64
	chargesBreakdown string
	roundOff         float64
	total            float64
}

// GenerateBill creates or syncs the order's bill like FloCafe
// POST /api/bills/generate (main/routes/bills.ts:761).
func GenerateBill(actorID string, orderID int64) (GeneratedBill, error) {
	if _, err := perm.Require(actorID, "bills.generate"); err != nil {
		return GeneratedBill{}, err
	}
	db, err := store.Open()
	if err != nil {
		return GeneratedBill{}, err
	}
	defer db.Close()
	billCols, err := store.ColumnSet(db, "bills")
	if err != nil {
		return GeneratedBill{}, err
	}
	order, err := loadOrderForBill(db, orderID)
	if err != nil {
		return GeneratedBill{}, err
	}
	total, roundOff := payableBillTotal(db, order.total, order.roundOff)
	now := store.NowDB()
	var existingID int64
	var existingSplit string
	var existingPaid float64
	err = db.QueryRow(`SELECT id, COALESCE(split_group_id,''), COALESCE(paid_amount,0) FROM bills WHERE order_id = ? ORDER BY id LIMIT 1`, orderID).
		Scan(&existingID, &existingSplit, &existingPaid)
	if err == nil && existingID > 0 {
		if existingSplit != "" || order.status == "cancelled" {
			return loadGeneratedBill(db, existingID, orderID)
		}
		balance := math.Max(0, total-existingPaid)
		tx, err := db.Begin()
		if err != nil {
			return GeneratedBill{}, err
		}
		defer flows.Rollback(tx)
		sets := []string{"subtotal = ?", "tax_amount = ?", "tax_breakdown = ?", "tax_snapshot = ?",
			"discount_amount = ?", "discount_type = ?", "discount_value = ?", "discount_reason = ?",
			"delivery_charge = ?", "packaging_charge = ?", "service_charge = ?", "round_off = ?",
			"total = ?", "balance = ?", "updated_at = ?"}
		args := []any{order.subtotal, order.taxAmount, order.taxBreakdown, order.taxSnapshot,
			order.discountAmount, nullableString(order.discountType), nullableNumber(order.discountValue),
			nullableString(order.discountReason), order.deliveryCharge, order.packagingCharge,
			order.serviceCharge, roundOff, total, balance, now}
		if billCols["charges_breakdown"] {
			sets = append(sets, "charges_breakdown = ?")
			args = append(args, nullableString(order.chargesBreakdown))
		}
		args = append(args, existingID)
		if _, err := tx.Exec(`UPDATE bills SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
			return GeneratedBill{}, err
		}
		if err := flows.Commit(tx); err != nil {
			return GeneratedBill{}, err
		}
		return loadGeneratedBill(db, existingID, orderID)
	}
	if order.status == "cancelled" {
		return GeneratedBill{}, errors.New("Cannot generate a bill for a cancelled order")
	}
	settings, err := store.ReadSettings(db)
	if err != nil {
		return GeneratedBill{}, err
	}
	timezone := store.FirstNonEmpty(settings["timezone"], "UTC")
	date := store.DateStamp(timezone)
	billPrefix := store.FirstNonEmpty(settings["invoice_number_prefix"], "INV")
	billIncludePeriod := settings["invoice_number_include_period"] != "false"
	billBucket := date
	if store.FirstNonEmpty(settings["invoice_number_reset_period"], "daily") == "never" {
		billBucket = "ALL"
	}
	billNumber, err := store.NextNumber(db, "bills", billBucket, billPrefix, date, billIncludePeriod)
	if err != nil {
		return GeneratedBill{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return GeneratedBill{}, err
	}
	defer flows.Rollback(tx)
	var cols, marks []string
	var args []any
	add := func(name string, value any) {
		if !billCols[name] {
			return
		}
		cols = append(cols, name)
		marks = append(marks, "?")
		args = append(args, value)
	}
	add("bill_number", billNumber)
	add("order_id", orderID)
	add("customer_id", nullableString(order.customerID))
	add("subtotal", order.subtotal)
	add("tax_amount", order.taxAmount)
	add("tax_breakdown", order.taxBreakdown)
	add("tax_snapshot", order.taxSnapshot)
	add("discount_amount", order.discountAmount)
	add("discount_type", nullableString(order.discountType))
	add("discount_value", nullableNumber(order.discountValue))
	add("discount_reason", nullableString(order.discountReason))
	add("coupon_code", nullableString(order.couponCode))
	add("delivery_charge", order.deliveryCharge)
	add("packaging_charge", order.packagingCharge)
	add("service_charge", order.serviceCharge)
	add("charges_breakdown", nullableString(order.chargesBreakdown))
	add("round_off", roundOff)
	add("total", total)
	add("paid_amount", 0)
	add("balance", total)
	add("payment_details", "")
	add("created_at", now)
	add("updated_at", now)
	q := "INSERT INTO bills (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(marks, ", ") + ")"
	res, err := tx.Exec(q, args...)
	if err != nil {
		return GeneratedBill{}, fmt.Errorf("insert bill: %w", err)
	}
	billID, _ := res.LastInsertId()
	if err := flows.Init(context.Background(), tx, flows.BillFlow, billID); err != nil {
		return GeneratedBill{}, fmt.Errorf("init bill: %w", err)
	}
	if err := flows.Commit(tx); err != nil {
		return GeneratedBill{}, err
	}
	return loadGeneratedBill(db, billID, orderID)
}

func nullableNumber(v float64) any {
	if v == 0 {
		return nil
	}
	return v
}

func loadOrderForBill(db *sql.DB, orderID int64) (generateBillOrder, error) {
	var o generateBillOrder
	chargesExpr := "''"
	if dbHasColumn(db, "orders", "charges_breakdown") {
		chargesExpr = "COALESCE(charges_breakdown,'')"
	}
	err := db.QueryRow(`SELECT id, COALESCE(status,''), COALESCE(customer_id,''), COALESCE(subtotal,0),
		COALESCE(tax_amount,0), COALESCE(tax_breakdown,'[]'), COALESCE(tax_snapshot,'null'),
		COALESCE(discount_amount,0), COALESCE(discount_type,''), COALESCE(discount_value,0),
		COALESCE(discount_reason,''), COALESCE(coupon_code,''), COALESCE(delivery_charge,0), COALESCE(packaging_charge,0),
		COALESCE(service_charge,0), `+chargesExpr+`, COALESCE(round_off,0), COALESCE(total,0)
		FROM orders WHERE id = ?`, orderID).Scan(&o.id, &o.status, &o.customerID, &o.subtotal,
		&o.taxAmount, &o.taxBreakdown, &o.taxSnapshot, &o.discountAmount, &o.discountType,
		&o.discountValue, &o.discountReason, &o.couponCode, &o.deliveryCharge, &o.packagingCharge,
		&o.serviceCharge, &o.chargesBreakdown, &o.roundOff, &o.total)
	if err == sql.ErrNoRows {
		return o, errors.New("Order not found")
	}
	return o, err
}

func dbHasColumn(db *sql.DB, table, column string) bool {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil && name == column {
			return true
		}
	}
	return false
}

// payableBillTotal applies FloCafe's payable rounding to the order total
// (main/routes/bills.ts:906).
func payableBillTotal(db *sql.DB, orderTotal, orderRoundOff float64) (float64, float64) {
	settings, err := store.ReadSettings(db)
	if err == nil {
		country := store.SettingsFromMap(settings).Country
		if pack, err := store.LoadPack(db, country); err == nil && pack != nil {
			cleaned := decimal.NewFromFloat(orderTotal)
			if currency := settings["currency"]; currency != "" {
				_ = cleaned
			}
			if t, adj, err := tax.ApplyPayableRounding(cleaned, *pack, settings["currency"]); err == nil {
				tf, _ := t.Float64()
				af, _ := adj.Float64()
				return tf, af
			}
		}
	}
	return orderTotal + orderRoundOff, orderRoundOff
}

func loadGeneratedBill(db *sql.DB, billID, orderID int64) (GeneratedBill, error) {
	var b GeneratedBill
	err := db.QueryRow(`SELECT id, COALESCE(order_id,0), COALESCE(bill_number,''), COALESCE(subtotal,0),
		COALESCE(tax_amount,0), COALESCE(discount_amount,0), COALESCE(service_charge,0),
		COALESCE(packaging_charge,0), COALESCE(round_off,0), COALESCE(total,0), COALESCE(balance,0)
		FROM bills WHERE id = ?`, billID).Scan(&b.BillID, &b.OrderID, &b.BillNumber, &b.Subtotal,
		&b.TaxAmount, &b.DiscountAmount, &b.ServiceCharge, &b.PackagingCharge, &b.RoundOff, &b.Total, &b.Balance)
	if err != nil {
		return GeneratedBill{}, err
	}
	if b.OrderID == 0 {
		b.OrderID = orderID
	}
	return b, nil
}
