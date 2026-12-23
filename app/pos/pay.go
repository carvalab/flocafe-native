package pos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"app/cashsessions"
	"app/flows"
	"app/loyalty"
	"app/machine"
	"app/payments"
	"app/store"
	"app/tax"
	"app/whatsapp"
)

type PaidBill struct {
	BillID              int64
	BillNumber          string
	OrderID             int64
	Subtotal            float64
	TaxAmount           float64
	DiscountAmount      float64
	ServiceCharge       float64
	PackagingCharge     float64
	DeliveryCharge      float64
	RoundOff            float64
	Total               float64
	PaidAmount          float64
	Balance             float64
	PaymentStatus       string
	PaymentDetails      string
	PaidAt              string
	LoyaltyPointsEarned float64 `json:"loyaltyPointsEarned"`
	Change              float64 `json:"-"`
}

// PayBill records a cash payment like POST /api/bills/:id/payments.
func PayBill(billID int64, tendered float64) (PaidBill, error) {
	return PayBillWithMethod(billID, "cash", 0, tendered)
}

// PayBillWithMethod records cash, card or a configured custom payment method.
// method is "cash", "card" or "custom" with paymentMethodID naming an active row.
func PayBillWithMethod(billID int64, method string, paymentMethodID int64, tendered float64) (PaidBill, error) {
	return PayBillWithCustomer(billID, method, paymentMethodID, tendered, "")
}

// PayBillWithCustomer also accepts wallet payment and associates customerID
// with the bill, like POST /api/bills/:id/payment (main/routes/bills.ts:2760-2805).
func PayBillWithCustomer(billID int64, method string, paymentMethodID int64, tendered float64, customerID string) (PaidBill, error) {
	return payBillActor("", billID, method, paymentMethodID, tendered, customerID)
}

func payBillActor(actorID string, billID int64, method string, paymentMethodID int64, tendered float64, customerID string) (PaidBill, error) {
	db, err := store.Open()
	if err != nil {
		return PaidBill{}, err
	}
	defer db.Close()
	var bill PaidBill
	var paidBefore float64
	var billCustomer string
	err = db.QueryRow(`SELECT id, bill_number, order_id, COALESCE(subtotal,0), COALESCE(tax_amount,0),
		COALESCE(discount_amount,0), COALESCE(service_charge,0), COALESCE(packaging_charge,0),
		COALESCE(delivery_charge,0), COALESCE(round_off,0), COALESCE(total,0), COALESCE(paid_amount,0),
		COALESCE(payment_status,'unpaid'), COALESCE(payment_details,''), COALESCE(customer_id,'')
		FROM bills WHERE id = ?`, billID).Scan(
		&bill.BillID, &bill.BillNumber, &bill.OrderID, &bill.Subtotal, &bill.TaxAmount,
		&bill.DiscountAmount, &bill.ServiceCharge, &bill.PackagingCharge, &bill.DeliveryCharge,
		&bill.RoundOff, &bill.Total, &paidBefore, &bill.PaymentStatus, &bill.PaymentDetails, &billCustomer)
	if err != nil {
		return PaidBill{}, err
	}
	var orderCustomer string
	_ = db.QueryRow(`SELECT COALESCE(customer_id,'') FROM orders WHERE id = ?`, bill.OrderID).Scan(&orderCustomer)
	associated := billCustomer
	if associated == "" {
		associated = orderCustomer
	}
	requested := strings.TrimSpace(customerID)
	if requested != "" && associated != "" && associated != requested {
		return PaidBill{}, fmt.Errorf("Payment customer does not match the bill customer")
	}
	if strings.TrimSpace(method) == "wallet" && associated == "" {
		return PaidBill{}, fmt.Errorf("Wallet payment requires a customer associated with the bill")
	}
	if associated == "" {
		associated = requested
	}
	return payBillResolved(actorID, db, bill, paidBefore, method, paymentMethodID, tendered, associated)
}

func payBillResolved(actorID string, db *sql.DB, bill PaidBill, paidBefore float64, method string, paymentMethodID int64, tendered float64, effectiveCustomer string) (PaidBill, error) {
	settings, err := store.ReadSettings(db)
	if err != nil {
		return PaidBill{}, err
	}
	factor := math.Pow(10, float64(tax.CurrencyDecimals(settings["currency"])))
	billID := bill.BillID
	if effectiveCustomer != "" {
		var found string
		if err := db.QueryRow(`SELECT id FROM customers WHERE id = ?`, effectiveCustomer).Scan(&found); err != nil {
			return PaidBill{}, fmt.Errorf("Customer not found")
		}
	}
	method = strings.TrimSpace(method)
	if method == "" {
		method = "cash"
	}
	if method == "wallet" && effectiveCustomer == "" {
		return PaidBill{}, fmt.Errorf("Wallet payment requires a customer associated with the bill")
	}
	_ = cashsessions.EnsureSchemaFull(db)
	sessionID := cashsessions.OpenSessionID(db, actorID)
	now := store.NowDB()
	var line map[string]any
	switch method {
	case "cash":
		totalCents := math.Round(bill.Total * factor)
		tenderedCents := math.Round(tendered * factor)
		if tenderedCents < totalCents {
			return PaidBill{}, fmt.Errorf("cash tendered %.2f is less than total %.2f", tendered, bill.Total)
		}
		change := (tenderedCents - totalCents) / factor
		bill.Change = change
		line = map[string]any{
			"method": "cash", "cash_session_id": sessionID, "amount": bill.Total,
			"requested_amount": tendered, "amount_omitted": false,
			"tendered_amount": tendered, "change_amount": change, "timestamp": now,
		}
		payments.StampCollector(line, actorID)
	case "card", "custom", "wallet":
		if bill.PaymentStatus == "paid" {
			return PaidBill{}, fmt.Errorf("bill is already paid")
		}
		line = map[string]any{
			"method": method, "cash_session_id": sessionID, "amount": bill.Total,
			"requested_amount": bill.Total, "amount_omitted": false, "timestamp": now,
		}
		if method == "custom" {
			configured, err := payments.GetActive(paymentMethodID)
			if err != nil {
				return PaidBill{}, err
			}
			line["method"] = configured.Name
			line["payment_method_id"] = configured.ID
		}
		payments.StampCollector(line, actorID)
	default:
		return PaidBill{}, fmt.Errorf("Unsupported payment method")
	}
	details, err := payments.AppendLine(bill.PaymentDetails, line)
	if err != nil {
		return PaidBill{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return PaidBill{}, err
	}
	defer flows.Rollback(tx)
	balanceCents := int64(math.Round((bill.Total - paidBefore) * factor))
	if balanceCents < 0 {
		balanceCents = 0
	}
	delivered, err := kitchenDelivered(tx, settings, bill.BillID, bill.OrderID)
	if err != nil {
		return PaidBill{}, err
	}
	eventName := "pay"
	var eventData any = flows.AmountData{AmountCents: balanceCents}
	if balanceCents <= 0 {
		eventName = "settle"
		eventData = nil
	}
	billCtx := flows.BillCtx{
		BalanceCents:     balanceCents,
		KitchenDelivered: delivered,
		CashTender:       method == "cash",
		OpenSession:      settings["require_open_shift"] != "true" || sessionID > 0,
	}
	// Bill pay and settle have no effects.
	billStatus, _, err := flows.Move(context.Background(), tx, flows.BillFlow, billID, billCtx,
		machine.Event{Name: eventName, Data: eventData})
	if err != nil {
		return PaidBill{}, mapBillPayRefusal(err, bill.PaymentStatus)
	}
	if effectiveCustomer != "" && billCustomerEmpty(tx, billID) {
		if _, err := tx.Exec(`UPDATE bills SET customer_id = ?, updated_at = ? WHERE id = ?`, effectiveCustomer, now, billID); err != nil {
			return PaidBill{}, err
		}
	}
	_, err = tx.Exec(`UPDATE bills SET paid_amount = ?, balance = 0,
		payment_details = ?, paid_at = ?, updated_at = ? WHERE id = ?`,
		bill.Total, details, now, now, billID)
	if err != nil {
		return PaidBill{}, err
	}
	if method == "wallet" {
		amountCents := int64(math.Round(bill.Total * factor))
		if _, err := loyalty.RedeemWallet(tx, effectiveCustomer, billID, bill.BillNumber, amountCents, factor, now); err != nil {
			return PaidBill{}, err
		}
	}
	var pointsEarned float64
	if billStatus == "paid" {
		pointsEarned, err = loyalty.EarnOnPaid(tx, billID, effectiveCustomer, factor, now)
		if err != nil {
			return PaidBill{}, err
		}
	}
	// FloCafe main/routes/bills.ts:3614: the paid bill reconciles its order
	// and releases the table in the same transaction.
	if billStatus == "paid" {
		if err := flows.ReconcileOrderSettlement(context.Background(), tx, bill.OrderID, now); err != nil {
			return PaidBill{}, err
		}
	}
	if err := flows.Commit(tx); err != nil {
		return PaidBill{}, err
	}
	bill.PaidAmount = bill.Total
	bill.Balance = 0
	bill.PaymentStatus = "paid"
	bill.PaymentDetails = details
	bill.PaidAt = now
	bill.LoyaltyPointsEarned = pointsEarned
	// FloCafe sends the bill rules after payment (main/routes/bills.ts:3069,3884,4150).
	if billStatus == "paid" {
		earned := pointsEarned
		go whatsapp.Default().TriggerBillPaidAutomation(context.Background(), billID, &earned)
	}
	return bill, nil
}

func billCustomerEmpty(tx *sql.Tx, billID int64) bool {
	var c string
	return tx.QueryRow(`SELECT COALESCE(customer_id,'') FROM bills WHERE id = ?`, billID).Scan(&c) == nil && c == ""
}

func GetBill(billID int64) (PaidBill, error) {
	db, err := store.Open()
	if err != nil {
		return PaidBill{}, err
	}
	defer db.Close()
	var bill PaidBill
	err = db.QueryRow(`SELECT id, bill_number, order_id, COALESCE(subtotal,0), COALESCE(tax_amount,0),
		COALESCE(discount_amount,0), COALESCE(service_charge,0), COALESCE(packaging_charge,0),
		COALESCE(delivery_charge,0), COALESCE(round_off,0), COALESCE(total,0), COALESCE(paid_amount,0),
		COALESCE(balance,0), COALESCE(payment_status,'unpaid'), COALESCE(payment_details,''), COALESCE(paid_at,'')
		FROM bills WHERE id = ?`, billID).Scan(&bill.BillID, &bill.BillNumber, &bill.OrderID, &bill.Subtotal,
		&bill.TaxAmount, &bill.DiscountAmount, &bill.ServiceCharge, &bill.PackagingCharge, &bill.DeliveryCharge,
		&bill.RoundOff, &bill.Total, &bill.PaidAmount, &bill.Balance, &bill.PaymentStatus, &bill.PaymentDetails, &bill.PaidAt)
	return bill, err
}

// kitchenDelivered mirrors FloCafe checkKitchenDeliveryStatus (main/routes/bills.ts:293).
func kitchenDelivered(tx *sql.Tx, settings map[string]string, billID, orderID int64) (bool, error) {
	if settings["require_kitchen_delivered_before_settlement"] != "true" || settings["kds_enabled"] == "false" {
		return true, nil
	}
	var orderType string
	err := tx.QueryRow(`SELECT COALESCE(type,'') FROM orders WHERE id = ?`, orderID).Scan(&orderType)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	if settings["service_model"] == "hybrid" {
		if orderType != "dine_in" {
			return true, nil
		}
	} else if settings["billing_type"] == "prepaid" {
		return true, nil
	}
	var rel string
	if err := tx.QueryRow(`SELECT COALESCE(release_status,'') FROM orders WHERE id = ?`, orderID).Scan(&rel); err != nil && err != sql.ErrNoRows {
		return false, err
	}
	if rel != "" && rel != "released" {
		return true, nil
	}
	hasBillItems := false
	var one int
	if err := tx.QueryRow(`SELECT 1 FROM bill_items WHERE bill_id = ? LIMIT 1`, billID).Scan(&one); err == nil {
		hasBillItems = true
	} else if err != sql.ErrNoRows {
		return false, err
	}
	var undelivered int
	if hasBillItems {
		err = tx.QueryRow(`SELECT COUNT(*) FROM bill_items bi JOIN order_items oi ON oi.id = bi.order_item_id
			WHERE bi.bill_id = ? AND bi.quantity > 0 AND oi.order_id = ?
			AND oi.status IN ('pending','preparing','ready')`, billID, orderID).Scan(&undelivered)
	} else {
		err = tx.QueryRow(`SELECT COUNT(*) FROM order_items WHERE order_id = ? AND status IN ('pending','preparing','ready')`, orderID).Scan(&undelivered)
	}
	if err != nil {
		return false, err
	}
	return undelivered == 0, nil
}

func mapBillPayRefusal(err error, status string) error {
	var ref *machine.RefusalError
	if !errors.As(err, &ref) {
		return err
	}
	if ref.Code() == "event_not_allowed" {
		if status == "paid" {
			return errors.New("bill is already paid")
		}
		if status == "refunded" || status == "partially_refunded" {
			return errors.New("Cannot accept payment on a refunded bill")
		}
	}
	return flows.ExplainRefusal(err)
}
