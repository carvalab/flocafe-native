package split

// projectSourceItems mirrors FloCafe projectOrderItems for a split-again
// source check (main/services/bill-item-projection.ts:273, used by the
// re-split branch of POST /api/bills/:id/split-check at
// main/routes/bills.ts:2160-2226): the check's own bill_items rows select the
// order items and scale subtotal and total to its quantity share. SplitParts
// reads quantities and line totals only, so the per-item tax fields are kept
// as the order holds them.
func projectSourceItems(orderItems []SourceItem, allocs []PartItem, decimals int) ([]SourceItem, error) {
	if len(allocs) == 0 {
		return nil, errString("This check has no divisible item allocation")
	}
	byID := map[int64]SourceItem{}
	for _, it := range orderItems {
		byID[it.ID] = it
	}
	var out []SourceItem
	for _, a := range allocs {
		it, ok := byID[a.ItemID]
		if !ok || a.Quantity < 1 {
			return nil, errString("This check has no divisible item allocation")
		}
		if isTerminalItemStatus(it.Status) {
			continue
		}
		ratio := 1.0
		if it.Quantity > 0 {
			ratio = float64(a.Quantity) / float64(it.Quantity)
		}
		p := it
		p.Quantity = a.Quantity
		p.Subtotal = roundDecimals(it.Subtotal*ratio, decimals)
		p.Total = roundDecimals(it.Total*ratio, decimals)
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, errString("This check has no divisible item allocation")
	}
	return out, nil
}

func isTerminalItemStatus(status string) bool {
	switch status {
	case "cancelled", "voided", "void_adjustment", "refunded":
		return true
	}
	return false
}
