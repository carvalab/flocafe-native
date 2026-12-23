// Package split divides a check like FloCafe: guest checks by item quantity
// (bills + bill_items) and partial cash payments (bills.payment_details rows).
package split

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"app/money"
	"app/payments"
)

type SourceItem struct {
	ID           int64
	OrderID      int64
	ProductID    string
	Name         string
	Quantity     int
	UnitPrice    float64
	Subtotal     float64
	TaxAmount    float64
	TaxBreakdown string
	TaxSnapshot  string
	TaxType      string
	Total        float64
	Status       string
}

type SourceBill struct {
	ID               int64
	Decimals         int
	BillNumber       string
	OrderID          int64
	OrderType        string
	PaymentStatus    string
	PaidAmount       float64
	PaymentDetails   string
	Subtotal         float64
	TaxAmount        float64
	DiscountAmount   float64
	DiscountType     string
	DiscountValue    float64
	DiscountReason   string
	DeliveryCharge   float64
	PackagingCharge  float64
	ServiceCharge    float64
	ChargesBreakdown string
	RoundOff         float64
	Total            float64
	TaxBreakdown     string
	TaxSnapshot      string
	SplitGroupID     string
	SplitLabel       string
}

type CheckItem struct {
	ItemID   int64 `json:"itemID"`
	Quantity int   `json:"quantity"`
}

type CheckInput struct {
	Label string      `json:"label"`
	Items []CheckItem `json:"items"`
}

type PartItem struct {
	ItemID   int64
	Quantity int
}

type Part struct {
	Label            string
	Subtotal         float64
	TaxAmount        float64
	DiscountAmount   float64
	DiscountType     string
	DiscountValue    float64
	DiscountReason   string
	DeliveryCharge   float64
	PackagingCharge  float64
	ServiceCharge    float64
	ChargesBreakdown string
	RoundOff         float64
	Total            float64
	Balance          float64
	PaymentStatus    string
	TaxBreakdown     []money.TaxBreakdown
	TaxBreakdownJSON string
	TaxSnapshot      string
	Items            []PartItem
}

type PaymentRecord struct {
	Method          string  `json:"method"`
	PaymentMethodID int64   `json:"payment_method_id,omitempty"`
	CashSessionID   int64   `json:"cash_session_id"`
	Amount          float64 `json:"amount"`
	RequestedAmount float64 `json:"requested_amount"`
	AmountOmitted   bool    `json:"amount_omitted"`
	TenderedAmount  float64 `json:"tendered_amount"`
	ChangeAmount    float64 `json:"change_amount"`
	Timestamp       string  `json:"timestamp"`
	CollectedBy     string  `json:"collected_by,omitempty"`
}

// MarshalJSON keeps cash tender fields on cash rows only, like FloCafe's payment rows.
func (r PaymentRecord) MarshalJSON() ([]byte, error) {
	row := map[string]any{
		"method": r.Method, "cash_session_id": r.CashSessionID, "amount": r.Amount,
		"requested_amount": r.RequestedAmount, "amount_omitted": r.AmountOmitted, "timestamp": r.Timestamp,
	}
	payments.StampCollector(row, r.CollectedBy)
	if r.PaymentMethodID != 0 {
		row["payment_method_id"] = r.PaymentMethodID
	}
	if r.Method == "cash" {
		row["tendered_amount"] = r.TenderedAmount
		row["change_amount"] = r.ChangeAmount
	}
	return json.Marshal(row)
}

type PaymentState struct {
	BillID         int64
	BillNumber     string
	Total          float64
	PaidAmount     float64
	Balance        float64
	PaymentStatus  string
	PaymentDetails string
	Payments       []PaymentRecord
	PaymentCount   int
	// CashSessionID is the open shift stamped on each new payment line
	// (FloCafe main/routes/bills.ts:3530).
	CashSessionID int64
	CollectedBy   string
}

// EqualShareAmounts divides a balance into count equal cash parts in minor units.
func EqualShareAmounts(balance float64, factor int64, count int) []float64 {
	shares := money.AllocateEqualShares(int64(math.Round(balance*float64(factor))), count)
	out := make([]float64, len(shares))
	for i, s := range shares {
		out[i] = float64(s) / float64(factor)
	}
	return out
}

// ApplyPayment records one cash tender like FloCafe POST /api/bills/:id/payments.
func ApplyPayment(state PaymentState, tendered float64, factor int64, now string) (PaymentState, PaymentRecord, error) {
	return ApplyMethodPayment(state, "cash", 0, tendered, factor, now)
}

// ApplyMethodPayment records cash, card or a resolved custom method name.
func ApplyMethodPayment(state PaymentState, method string, paymentMethodID int64, amount float64, factor int64, now string) (PaymentState, PaymentRecord, error) {
	if method == "" {
		method = "cash"
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		if method == "cash" {
			return state, PaymentRecord{}, fmt.Errorf("cash received must be greater than zero")
		}
		return state, PaymentRecord{}, fmt.Errorf("payment amount must be greater than zero")
	}
	if state.PaymentStatus == "paid" || state.Balance <= 0 {
		return state, PaymentRecord{}, fmt.Errorf("bill is already paid")
	}
	requestedMinor := int64(math.Round(amount * float64(factor)))
	remainingMinor := int64(math.Round(state.Balance * float64(factor)))
	appliedMinor := requestedMinor
	if method == "cash" {
		if appliedMinor > remainingMinor {
			appliedMinor = remainingMinor
		}
	} else if appliedMinor > remainingMinor {
		return state, PaymentRecord{}, fmt.Errorf("Non-cash payment exceeds the bill balance")
	}
	if appliedMinor <= 0 {
		return state, PaymentRecord{}, fmt.Errorf("payment amount must be greater than zero")
	}
	changeMinor := int64(0)
	if method == "cash" {
		changeMinor = requestedMinor - appliedMinor
	}
	rec := PaymentRecord{
		Method: method, PaymentMethodID: paymentMethodID, CashSessionID: state.CashSessionID,
		Amount:          float64(appliedMinor) / float64(factor),
		RequestedAmount: float64(requestedMinor) / float64(factor), AmountOmitted: false,
		TenderedAmount: float64(requestedMinor) / float64(factor),
		ChangeAmount:   float64(changeMinor) / float64(factor), Timestamp: now,
		CollectedBy: state.CollectedBy,
	}
	paidMinor := int64(math.Round(state.PaidAmount*float64(factor))) + appliedMinor
	totalMinor := int64(math.Round(state.Total * float64(factor)))
	balanceMinor := totalMinor - paidMinor
	if balanceMinor < 0 {
		balanceMinor = 0
	}
	status := "partial"
	if balanceMinor == 0 {
		status = "paid"
	}
	next := state
	next.PaidAmount = float64(paidMinor) / float64(factor)
	next.Balance = float64(balanceMinor) / float64(factor)
	next.PaymentStatus = status
	next.Payments = append(append([]PaymentRecord(nil), state.Payments...), rec)
	next.PaymentCount = len(next.Payments)
	details, err := payments.AppendLine(state.PaymentDetails, rec)
	if err != nil {
		return state, PaymentRecord{}, err
	}
	next.PaymentDetails = details
	return next, rec, nil
}

type chargeEntry struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Type             string   `json:"type"`
	Rate             *float64 `json:"rate,omitempty"`
	Amount           float64  `json:"amount"`
	CalculationBasis string   `json:"calculation_basis"`
	Waived           bool     `json:"waived"`
	TaxCategoryID    *string  `json:"tax_category_id"`
}

func parseCharges(raw string) []chargeEntry {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var out []chargeEntry
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func sourceMinor(v float64, factor int64) int64 {
	return int64(math.Round(v * float64(factor)))
}

func minorToFloat(m int64, factor int64) float64 {
	return float64(m) / float64(factor)
}

func roundDecimals(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}

// SplitParts divides a bill into guest checks with FloCafe's allocation rules:
// weights are each check's share of the item totals, every money field is
// allocated in minor units with largest remainder, and tax/charges follow the
// same weights. FloCafe terms with tax included keep total = allocated total.
func SplitParts(bill SourceBill, items []SourceItem, checks []CheckInput) ([]Part, error) {
	if len(checks) < 2 || len(checks) > 20 {
		return nil, fmt.Errorf("Create between 2 and 20 guest checks")
	}
	active := make([]SourceItem, 0, len(items))
	byID := map[int64]SourceItem{}
	for _, it := range items {
		if it.Status == "cancelled" || it.Status == "voided" || it.Status == "void_adjustment" || it.Status == "refunded" {
			continue
		}
		active = append(active, it)
		byID[it.ID] = it
	}
	if len(active) == 0 {
		return nil, fmt.Errorf("This check has no divisible item allocation")
	}
	assigned := map[int64]int{}
	normalized := make([]CheckInput, len(checks))
	for i, ch := range checks {
		label := strings.TrimSpace(ch.Label)
		if len(label) > 40 {
			label = label[:40]
		}
		label = strings.TrimSpace(label)
		if label == "" {
			label = fmt.Sprintf("Guest %d", i+1)
		}
		if len(ch.Items) == 0 {
			return nil, fmt.Errorf("%s must contain at least one item", label)
		}
		seen := map[int64]bool{}
		for _, entry := range ch.Items {
			if _, ok := byID[entry.ItemID]; !ok || entry.Quantity < 1 {
				return nil, fmt.Errorf("Invalid item allocation in %s", label)
			}
			if seen[entry.ItemID] {
				return nil, fmt.Errorf("%s contains the same item more than once", label)
			}
			seen[entry.ItemID] = true
			assigned[entry.ItemID] += entry.Quantity
		}
		normalized[i] = CheckInput{Label: label, Items: append([]CheckItem(nil), ch.Items...)}
	}
	for _, it := range active {
		if assigned[it.ID] != it.Quantity {
			return nil, fmt.Errorf("Allocate all %d x %s", it.Quantity, it.Name)
		}
	}
	decimals := decimalsFor(bill, items)
	factor := money.MinorFactor(decimals)

	weights := make([]float64, len(normalized))
	for i, ch := range normalized {
		w := 0.0
		for _, entry := range ch.Items {
			it := byID[entry.ItemID]
			lineTotal := it.Total
			if lineTotal == 0 {
				lineTotal = it.Subtotal
			}
			if it.Quantity > 0 {
				w += lineTotal * float64(entry.Quantity) / float64(it.Quantity)
			}
		}
		weights[i] = w
	}

	parts := make([]Part, len(normalized))
	allocateField := func(total float64, signed bool) []float64 {
		var minor []int64
		if signed {
			minor = money.AllocateSignedMinorUnits(sourceMinor(total, factor), weights)
		} else {
			minor = money.AllocateMinorUnits(sourceMinor(total, factor), weights)
		}
		out := make([]float64, len(minor))
		for i := range minor {
			out[i] = minorToFloat(minor[i], factor)
		}
		return out
	}
	subtotals := allocateField(bill.Subtotal, false)
	taxes := allocateField(bill.TaxAmount, false)
	discounts := allocateField(bill.DiscountAmount, false)
	deliveries := allocateField(bill.DeliveryCharge, false)
	packagings := allocateField(bill.PackagingCharge, false)
	services := allocateField(bill.ServiceCharge, false)
	roundOffs := allocateField(bill.RoundOff, true)
	totals := allocateField(bill.Total, false)

	sourceCharges := parseCharges(bill.ChargesBreakdown)
	chargeAlloc := make([][]int64, len(sourceCharges))
	for ci, c := range sourceCharges {
		chargeAlloc[ci] = money.AllocateMinorUnits(sourceMinor(c.Amount, factor), weights)
	}
	otherChargeTotals := make([]float64, len(normalized))
	for i := range normalized {
		otherMinor := int64(0)
		for ci, c := range sourceCharges {
			if c.ID == "service_charge" || c.ID == "packaging_charge" {
				continue
			}
			amt := chargeAlloc[ci][i]
			if amt < 0 {
				amt = 0
			}
			otherMinor += amt
		}
		otherChargeTotals[i] = minorToFloat(otherMinor, factor)
	}

	exclusiveTax := snapshotHasExclusiveTax(bill.TaxSnapshot)
	taxMinors := make([]int64, len(normalized))
	for i := range normalized {
		taxMinors[i] = sourceMinor(taxes[i], factor)
	}

	// FloCafe highlights tax breakdown entries per part, reconciled to the part tax,
	// and keeps its nested per-item shape (main/routes/bills.ts:1332).
	checkItems := make([][]CheckItem, len(normalized))
	for i, ch := range normalized {
		checkItems[i] = ch.Items
	}
	componentWeights := taxBreakdownWeights(bill.TaxBreakdown, active, checkItems)
	breakdowns, breakdownJSON := allocateTaxBreakdown(bill.TaxBreakdown, taxMinors, weights, componentWeights, factor)
	snapshots := allocateTaxSnapshots(bill.TaxSnapshot, weights, factor)

	for i, ch := range normalized {
		p := Part{
			Label: ch.Label, Subtotal: subtotals[i], TaxAmount: taxes[i],
			DiscountAmount: discounts[i], DiscountType: bill.DiscountType,
			DiscountValue: bill.DiscountValue, DiscountReason: bill.DiscountReason,
			DeliveryCharge: deliveries[i], PackagingCharge: packagings[i],
			ServiceCharge: services[i], RoundOff: roundOffs[i], Total: totals[i],
			PaymentStatus: "unpaid", TaxBreakdown: breakdowns[i],
			TaxBreakdownJSON: breakdownJSON[i], TaxSnapshot: snapshots[i],
		}
		if exclusiveTax {
			p.Total = roundDecimals(subtotals[i]-discounts[i]+minorToFloat(taxMinors[i], factor)+
				deliveries[i]+packagings[i]+services[i]+otherChargeTotals[i]+roundOffs[i], decimals)
		}
		p.Balance = p.Total
		for _, entry := range ch.Items {
			p.Items = append(p.Items, PartItem{ItemID: entry.ItemID, Quantity: entry.Quantity})
		}
		if len(sourceCharges) > 0 {
			entries := make([]chargeEntry, len(sourceCharges))
			for ci, c := range sourceCharges {
				e := c
				e.Amount = minorToFloat(chargeAlloc[ci][i], factor)
				entries[ci] = e
			}
			p.ChargesBreakdown = mustMarshal(entries)
		} else {
			p.ChargesBreakdown = "[]"
		}
		parts[i] = p
	}
	return parts, nil
}

func decimalsFor(bill SourceBill, items []SourceItem) int {
	_ = items
	return bill.Decimals
}
