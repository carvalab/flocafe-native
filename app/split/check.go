package split

import (
	"math"

	"app/store"
)

func GetCheck(billID int64) (CheckView, error) {
	db, err := store.Open()
	if err != nil {
		return CheckView{}, err
	}
	defer db.Close()
	row, cols, err := loadBillRow(db, billID)
	if err != nil {
		return CheckView{}, err
	}
	currency, symbol, decimals, _, err := loadCurrency(db)
	if err != nil {
		return CheckView{}, err
	}
	orderType, _, tableNumber, err := orderInfo(db, row.bill.OrderID)
	if err != nil {
		return CheckView{}, err
	}
	items, err := loadItemViews(db, row.bill.OrderID)
	if err != nil {
		return CheckView{}, err
	}
	view := CheckView{
		BillID: row.bill.ID, BillNumber: row.bill.BillNumber, OrderID: row.bill.OrderID,
		OrderType: orderType, TableNumber: tableNumber, Currency: currency, Symbol: symbol,
		Decimals: decimals, Subtotal: row.bill.Subtotal, TaxAmount: row.bill.TaxAmount,
		DiscountAmount: row.bill.DiscountAmount, ServiceCharge: row.bill.ServiceCharge,
		PackagingCharge: row.bill.PackagingCharge, DeliveryCharge: row.bill.DeliveryCharge,
		RoundOff: row.bill.RoundOff, Total: row.bill.Total, PaidAmount: row.paidAmount,
		Balance: row.balance, PaymentStatus: row.bill.PaymentStatus,
		PaymentDetails: row.bill.PaymentDetails, SplitGroupID: row.bill.SplitGroupID,
		SplitLabel: row.bill.SplitLabel, Items: items, Payments: parsePaymentViews(row.bill.PaymentDetails),
		Parts: []PartView{},
	}
	if view.SplitGroupID == "" {
		return view, nil
	}
	view.IsSplit = true
	rows, err := loadGroupBillRows(db, view.SplitGroupID, cols)
	if err != nil {
		return CheckView{}, err
	}
	for index, r := range rows {
		p := PartView{
			Index: index, BillID: r.bill.ID, BillNumber: r.bill.BillNumber, Label: r.bill.SplitLabel,
			Subtotal: r.bill.Subtotal, TaxAmount: r.bill.TaxAmount, DiscountAmount: r.bill.DiscountAmount,
			ServiceCharge: r.bill.ServiceCharge, PackagingCharge: r.bill.PackagingCharge,
			DeliveryCharge: r.bill.DeliveryCharge, RoundOff: r.bill.RoundOff, Total: r.bill.Total,
			PaidAmount: r.paidAmount, Balance: r.balance, PaymentStatus: r.bill.PaymentStatus,
			Payments: parsePaymentViews(r.bill.PaymentDetails),
		}
		items, err := loadPartItems(db, p.BillID)
		if err != nil {
			return CheckView{}, err
		}
		p.Items = items
		view.Parts = append(view.Parts, p)
	}
	return view, nil
}

func EqualShares(billID int64, count int) ([]float64, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	row, _, err := loadBillRow(db, billID)
	if err != nil {
		return nil, err
	}
	_, _, _, factor, err := loadCurrency(db)
	if err != nil {
		return nil, err
	}
	if count < 2 || count > 20 {
		return nil, errorString("Enter a whole number of 2 to 20 payers")
	}
	remainingMinor := int64(math.Round((row.bill.Total - row.paidAmount) * float64(factor)))
	if remainingMinor <= 0 {
		return nil, errorString("This bill is already paid")
	}
	if count > int(remainingMinor) {
		return nil, errorString("The balance is too small to divide between that many payers")
	}
	balance := float64(remainingMinor) / float64(factor)
	return EqualShareAmounts(balance, factor, count), nil
}

func PlanItems(billID int64, count int) ([]CheckPlan, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	row, _, err := loadBillRow(db, billID)
	if err != nil {
		return nil, err
	}
	items, err := loadSourceItems(db, row.bill.OrderID)
	if err != nil {
		return nil, err
	}
	if row.bill.SplitGroupID != "" {
		_, _, decimals, _, err := loadCurrency(db)
		if err != nil {
			return nil, err
		}
		allocs, err := loadSourceAllocations(db, row.bill.ID)
		if err != nil {
			return nil, err
		}
		items, err = projectSourceItems(items, allocs, decimals)
		if err != nil {
			return nil, err
		}
	}
	active := []SourceItem{}
	units := 0
	for _, it := range items {
		if it.Status == "cancelled" || it.Status == "voided" || it.Status == "void_adjustment" || it.Status == "refunded" {
			continue
		}
		active = append(active, it)
		units += it.Quantity
	}
	if units < 2 {
		return nil, errorString("At least two eligible item units are required")
	}
	if count < 2 {
		count = 2
	}
	if count > 20 || count > units {
		count = 20
		if count > units {
			count = units
		}
	}
	plans := make([]CheckPlan, count)
	for i := range plans {
		plans[i] = CheckPlan{Label: guestLabel(i)}
	}
	nextSlot := 0
	for _, it := range active {
		slots := make([]int, count)
		for u := 0; u < it.Quantity; u++ {
			slots[nextSlot%count]++
			nextSlot++
		}
		for i, q := range slots {
			if q > 0 {
				plans[i].Items = append(plans[i].Items, PlanItem{ItemID: it.ID, Name: it.Name, Quantity: q})
			}
		}
	}
	return plans, nil
}
