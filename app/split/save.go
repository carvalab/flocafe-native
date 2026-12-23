package split

import (
	"context"
	"strings"

	"app/flows"
	"app/store"
)

func guestLabel(i int) string {
	return "Guest " + itoa(i+1)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}

func errorString(s string) error { return errString(s) }

type errString string

func (e errString) Error() string { return string(e) }

func SplitCheck(billID int64, checks []CheckInput) (CheckView, error) {
	db, err := store.Open()
	if err != nil {
		return CheckView{}, err
	}
	defer db.Close()
	// Refuse before anything else, like main/routes/bills.ts:2094-2096.
	settings0, err := store.ReadSettings(db)
	if err != nil {
		return CheckView{}, err
	}
	if settings0["split_checks_enabled"] != "true" {
		return CheckView{}, errString("Split checks are not enabled")
	}
	row, cols, err := loadBillRow(db, billID)
	if err != nil {
		return CheckView{}, err
	}
	orderType, orderStatus, _, err := orderInfo(db, row.bill.OrderID)
	if err != nil {
		return CheckView{}, err
	}
	if orderStatus == "completed" || orderStatus == "cancelled" {
		return CheckView{}, errString("Cannot split a check for a completed or cancelled order")
	}
	if orderType != "dine_in" {
		return CheckView{}, errString("Only dine-in checks can be split")
	}
	if row.bill.PaymentStatus != "unpaid" || row.paidAmount != 0 || strings.TrimSpace(row.bill.PaymentDetails) != "" {
		return CheckView{}, errString("A check can only be split before any payment is recorded")
	}
	billCount, err := countBillsForOrder(db, row.bill.OrderID)
	if err != nil {
		return CheckView{}, err
	}
	// A group child may be divided again while unpaid; a second bill outside a
	// split group is legacy data and keeps the rejection
	// (main/routes/bills.ts:2132-2146).
	sourceGroupID := row.bill.SplitGroupID
	if sourceGroupID == "" && billCount > 1 {
		return CheckView{}, errString("This check has already been split")
	}
	_, _, decimals, _, err := loadCurrency(db)
	if err != nil {
		return CheckView{}, err
	}
	items, err := loadSourceItems(db, row.bill.OrderID)
	if err != nil {
		return CheckView{}, err
	}
	if sourceGroupID != "" {
		allocs, err := loadSourceAllocations(db, row.bill.ID)
		if err != nil {
			return CheckView{}, err
		}
		// A re-split divides the source check's own allocation rows, so
		// siblings' shares stay unclaimed (main/routes/bills.ts:2159-2161).
		items, err = projectSourceItems(items, allocs, decimals)
		if err != nil {
			return CheckView{}, err
		}
	}
	source := row.bill
	source.OrderType = orderType
	source.Decimals = decimals
	parts, err := SplitParts(source, items, checks)
	if err != nil {
		return CheckView{}, err
	}
	settings, err := store.ReadSettings(db)
	if err != nil {
		return CheckView{}, err
	}
	date := store.DateStamp(store.FirstNonEmpty(settings["timezone"], "UTC"))
	prefix := store.FirstNonEmpty(settings["invoice_number_prefix"], "INV")
	includePeriod := settings["invoice_number_include_period"] != "false"
	bucket := date
	if store.FirstNonEmpty(settings["invoice_number_reset_period"], "daily") == "never" {
		bucket = "ALL"
	}
	billNumbers := make([]string, len(parts))
	for i := 1; i < len(parts); i++ {
		n, err := store.NextNumber(db, "bills", bucket, prefix, date, includePeriod)
		if err != nil {
			return CheckView{}, err
		}
		billNumbers[i] = n
	}
	groupID := sourceGroupID
	if groupID == "" {
		groupID = newUUID()
	}
	// A check with no discount keeps the column NULL, as the source bill does.
	var discountValue any
	if source.DiscountType != "" {
		discountValue = source.DiscountValue
	}
	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return CheckView{}, err
	}
	defer flows.Rollback(tx)
	if err := updateSplitSource(tx, cols, row.bill.ID, groupID, parts[0].Label, parts[0], now); err != nil {
		return CheckView{}, err
	}
	billIDs := []int64{row.bill.ID}
	for i := 1; i < len(parts); i++ {
		p := parts[i]
		res, err := insertBillRow(tx, cols["charges_breakdown"], []colVal{
			{"bill_number", billNumbers[i]}, {"order_id", row.bill.OrderID}, {"customer_id", row.customerID},
			{"subtotal", p.Subtotal}, {"tax_amount", p.TaxAmount}, {"tax_breakdown", p.TaxBreakdownJSON},
			{"tax_snapshot", p.TaxSnapshot}, {"discount_amount", p.DiscountAmount},
			{"discount_type", nullableText(source.DiscountType)}, {"discount_value", discountValue},
			{"discount_reason", nullableText(source.DiscountReason)}, {"delivery_charge", p.DeliveryCharge},
			{"coupon_code", nullableText(row.couponCode)},
			{"packaging_charge", p.PackagingCharge}, {"service_charge", p.ServiceCharge},
			{"charges_breakdown", p.ChargesBreakdown}, {"round_off", p.RoundOff}, {"total", p.Total},
			{"paid_amount", 0}, {"balance", p.Total},
			{"split_group_id", groupID}, {"split_label", p.Label}, {"created_at", now}, {"updated_at", now},
		})
		if err != nil {
			return CheckView{}, err
		}
		if err := flows.Init(context.Background(), tx, flows.BillFlow, res); err != nil {
			return CheckView{}, err
		}
		billIDs = append(billIDs, res)
	}
	for i, p := range parts {
		if err := replaceBillItems(tx, billIDs[i], p.Items); err != nil {
			return CheckView{}, err
		}
	}
	if err := flows.Commit(tx); err != nil {
		return CheckView{}, err
	}
	return GetCheck(billID)
}
