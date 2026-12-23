package split

import (
	"encoding/json"
	"strings"

	"app/cashsessions"
	"app/payments"
	"app/store"
)

func PayPart(billID int64, tendered float64) (PayResult, error) {
	return PayPartWithMethod(billID, "cash", 0, tendered)
}

// PayPartWithMethod records a cash, card or custom payment on one bill or part.
func PayPartWithMethod(billID int64, method string, paymentMethodID int64, amount float64) (PayResult, error) {
	return payPartWithMethodActor(billID, method, paymentMethodID, amount, "")
}

func payPartWithMethodActor(billID int64, method string, paymentMethodID int64, amount float64, actorID string) (PayResult, error) {
	resolved, resolvedID, err := resolveMethod(method, paymentMethodID)
	if err != nil {
		return PayResult{}, err
	}
	db, err := store.Open()
	if err != nil {
		return PayResult{}, err
	}
	defer db.Close()
	row, _, err := loadBillRow(db, billID)
	if err != nil {
		return PayResult{}, err
	}
	_, _, _, factor, err := loadCurrency(db)
	if err != nil {
		return PayResult{}, err
	}
	state := PaymentState{
		BillID: row.bill.ID, BillNumber: row.bill.BillNumber, Total: row.bill.Total,
		PaidAmount: row.paidAmount, Balance: row.balance, PaymentStatus: row.bill.PaymentStatus,
		PaymentDetails: row.bill.PaymentDetails, Payments: parsePaymentRecords(row.bill.PaymentDetails),
		CashSessionID: cashsessions.OpenSessionID(db, actorID), CollectedBy: actorID,
	}
	now := store.NowDB()
	next, rec, err := ApplyMethodPayment(state, resolved, resolvedID, amount, factor, now)
	if err != nil {
		return PayResult{}, err
	}
	if err := updateBillPayment(db, billID, next, now); err != nil {
		return PayResult{}, err
	}
	paymentJSON, _ := json.Marshal(rec)
	ticketPath, ticketBytes, err := printPartTicket(db, billID, row.bill, next.PaymentCount, string(paymentJSON))
	if err != nil {
		return PayResult{}, err
	}
	tendered := rec.TenderedAmount
	if rec.Method != "cash" {
		tendered = rec.Amount
	}
	return PayResult{
		BillID: billID, BillNumber: row.bill.BillNumber, Applied: rec.Amount,
		Tendered: tendered, Change: rec.ChangeAmount, PaidAmount: next.PaidAmount,
		Balance: next.Balance, PaymentStatus: next.PaymentStatus,
		TicketPath: ticketPath, TicketBytes: ticketBytes,
	}, nil
}

func resolveMethod(method string, paymentMethodID int64) (string, int64, error) {
	switch strings.TrimSpace(method) {
	case "", "cash":
		return "cash", 0, nil
	case "card":
		return "card", 0, nil
	case "custom":
		configured, err := payments.GetActive(paymentMethodID)
		if err != nil {
			return "", 0, err
		}
		return configured.Name, configured.ID, nil
	}
	return "", 0, errorString("Unsupported payment method")
}
