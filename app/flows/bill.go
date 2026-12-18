package flows

import "app/machine"

// BillCtx holds the facts FloCafe's bill payment guards read.
type BillCtx struct {
	BalanceCents     int64 // unpaid balance before the event
	RefundableCents  int64 // paid minus refunded before the event
	KitchenDelivered bool  // no undelivered kitchen items
	CashTender       bool  // payment or refund uses cash
	OpenSession      bool  // a cash session is open
	LateRefund       bool  // refund needs owner PIN
	OwnerPIN         bool  // owner PIN was verified
}

// AmountData is the event data for pay and refund.
type AmountData struct {
	AmountCents int64
}

// RecalcData is the event data for the zero-total recalculation event.
type RecalcData struct {
	ZeroTotal  bool
	ZeroClosed bool // paid bill with zero paid_amount
}

func guardBillPayPartial(c BillCtx, e machine.Event) error {
	if !c.KitchenDelivered {
		return machine.Reason{Code: "kitchen_undelivered", Message: "Kitchen items must be delivered before billing" /* FloCafe main/routes/bills.ts:3406 */}
	}
	if c.CashTender && !c.OpenSession {
		return machine.Reason{Code: "session_required", Message: "No open shift: open a shift before taking cash" /* FloCafe main/services/shift-session-gate.ts:117 */}
	}
	d, ok := e.Data.(AmountData)
	if !ok || d.AmountCents <= 0 {
		return machine.Reason{Code: "amount_invalid", Message: "Payment amount is invalid" /* FloCafe main/routes/bills.ts:2651 */}
	}
	if d.AmountCents >= c.BalanceCents {
		return machine.Reason{Code: "not_partial", Message: "Payment covers the full balance"}
	}
	return nil
}

func guardBillPayFull(c BillCtx, e machine.Event) error {
	if !c.KitchenDelivered {
		return machine.Reason{Code: "kitchen_undelivered", Message: "Kitchen items must be delivered before billing" /* FloCafe main/routes/bills.ts:3406 */}
	}
	if c.CashTender && !c.OpenSession {
		return machine.Reason{Code: "session_required", Message: "No open shift: open a shift before taking cash" /* FloCafe main/services/shift-session-gate.ts:117 */}
	}
	d, ok := e.Data.(AmountData)
	if !ok || d.AmountCents <= 0 {
		return machine.Reason{Code: "amount_invalid", Message: "Payment amount is invalid" /* FloCafe main/routes/bills.ts:2651 */}
	}
	if d.AmountCents < c.BalanceCents {
		return machine.Reason{Code: "short_payment", Message: "Payment is less than the balance"}
	}
	return nil
}

func guardBillSettle(c BillCtx, _ machine.Event) error {
	if !c.KitchenDelivered {
		return machine.Reason{Code: "kitchen_undelivered", Message: "Kitchen items must be delivered before billing" /* FloCafe main/routes/bills.ts:3406 */}
	}
	return nil
}

func guardBillRefundPartial(c BillCtx, e machine.Event) error {
	if c.RefundableCents <= 0 {
		return machine.Reason{Code: "nothing_to_refund", Message: "Bill has nothing left to refund" /* FloCafe main/services/refund.ts:548 */}
	}
	if c.CashTender && !c.OpenSession {
		return machine.Reason{Code: "session_required", Message: "No open shift: open a shift before taking cash" /* FloCafe main/services/shift-session-gate.ts:117 */}
	}
	if c.LateRefund && !c.OwnerPIN {
		return machine.Reason{Code: "approver_pin_required", Message: "Owner PIN required to process a refund on a completed order" /* FloCafe main/routes/refunds.ts:306 */}
	}
	d, ok := e.Data.(AmountData)
	if !ok || d.AmountCents <= 0 {
		return machine.Reason{Code: "amount_invalid", Message: "Refund amount must be positive"}
	}
	if d.AmountCents >= c.RefundableCents {
		return machine.Reason{Code: "not_partial_refund", Message: "Refund closes the refundable balance"}
	}
	return nil
}

func guardBillRefundFull(c BillCtx, e machine.Event) error {
	if c.RefundableCents <= 0 {
		return machine.Reason{Code: "nothing_to_refund", Message: "Bill has nothing left to refund" /* FloCafe main/services/refund.ts:548 */}
	}
	if c.CashTender && !c.OpenSession {
		return machine.Reason{Code: "session_required", Message: "No open shift: open a shift before taking cash" /* FloCafe main/services/shift-session-gate.ts:117 */}
	}
	if c.LateRefund && !c.OwnerPIN {
		return machine.Reason{Code: "approver_pin_required", Message: "Owner PIN required to process a refund on a completed order" /* FloCafe main/routes/refunds.ts:306 */}
	}
	d, ok := e.Data.(AmountData)
	if !ok || d.AmountCents <= 0 {
		return machine.Reason{Code: "amount_invalid", Message: "Refund amount must be positive"}
	}
	if d.AmountCents < c.RefundableCents {
		return machine.Reason{Code: "short_refund", Message: "Refund is less than the refundable balance"}
	}
	return nil
}

func guardBillRecalcPaid(c BillCtx, e machine.Event) error {
	d, ok := e.Data.(RecalcData)
	if !ok || !d.ZeroTotal {
		return machine.Reason{Code: "not_zero_total", Message: "Bill total is not zero"}
	}
	if !c.KitchenDelivered {
		return machine.Reason{Code: "kitchen_undelivered", Message: "Kitchen items must be delivered before billing" /* FloCafe main/routes/bills.ts:3406 */}
	}
	return nil
}

func guardBillRecalcUnpaid(_ BillCtx, e machine.Event) error {
	d, ok := e.Data.(RecalcData)
	if !ok || !d.ZeroClosed {
		return machine.Reason{Code: "not_zero_closed", Message: "Paid bill has a non-zero paid amount"}
	}
	return nil
}

// Bill is the bills.payment_status machine. FloCafe reads partially_paid as a
// legacy alias of partial (main/routes/bills.ts:813,1876,2041) and never writes
// it, so it has the same outgoing edges as partial and no incoming edge.
var Bill = machine.Def[BillCtx]{
	ID:      "bill",
	Initial: "unpaid",
	States:  []string{"unpaid", "partial", "partially_paid", "paid", "partially_refunded", "refunded"},
	Legacy:  []string{"partially_paid"},
	T: []machine.T[BillCtx]{
		// apply_payment: main/routes/bills.ts:3527,3579.
		{Event: "pay", From: []string{"unpaid"}, To: "partial", Guard: guardBillPayPartial},
		{Event: "pay", From: []string{"unpaid"}, To: "paid", Guard: guardBillPayFull},
		{Event: "pay", From: []string{"partial", "partially_paid"}, To: "partial", Guard: guardBillPayPartial},
		{Event: "pay", From: []string{"partial", "partially_paid"}, To: "paid", Guard: guardBillPayFull},

		// settle_bill: main/routes/bills.ts:3256,3436 write paid.
		{Event: "settle", From: []string{"unpaid"}, To: "paid", Guard: guardBillSettle},
		{Event: "settle", From: []string{"partial", "partially_paid"}, To: "paid", Guard: guardBillSettle},

		// refund: main/services/refund.ts:766 writes partially_refunded or refunded.
		{Event: "refund", From: []string{"partial", "partially_paid"}, To: "partially_refunded", Guard: guardBillRefundPartial},
		{Event: "refund", From: []string{"partial", "partially_paid"}, To: "refunded", Guard: guardBillRefundFull},
		{Event: "refund", From: []string{"paid"}, To: "partially_refunded", Guard: guardBillRefundPartial},
		{Event: "refund", From: []string{"paid"}, To: "refunded", Guard: guardBillRefundFull},
		{Event: "refund", From: []string{"partially_refunded"}, To: "partially_refunded", Guard: guardBillRefundPartial},
		{Event: "refund", From: []string{"partially_refunded"}, To: "refunded", Guard: guardBillRefundFull},

		// recalculate_bill: main/routes/bills.ts:2061-2070.
		{Event: "recalc", From: []string{"unpaid"}, To: "paid", Guard: guardBillRecalcPaid},
		{Event: "recalc", From: []string{"partial", "partially_paid"}, To: "paid", Guard: guardBillRecalcPaid},
		// odd move: FloCafe main/routes/bills.ts:2065-2070 (paid flips to unpaid)
		{Event: "recalc", From: []string{"paid"}, To: "unpaid", Guard: guardBillRecalcUnpaid},
	},
}
