package pos

import (
	"context"
	"fmt"
	"strings"

	"app/flows"
	"app/inventory"
	"app/store"
)

type OrderItemInput struct {
	ProductID            string
	ProductName          string
	ProductSKU           string
	UnitPrice            float64
	Quantity             int
	Subtotal             float64
	TaxAmount            float64
	TaxBreakdownJSON     string
	TaxSnapshotJSON      string
	TaxType              string
	DiscountAmount       float64
	Total                float64
	SpecialInstructions  string
	VariantID            string
	VariantSelectionJSON string
	Addons               []OrderItemAddon
}

type CreateOrderInput struct {
	UserID           string
	TableID          string
	OrderType        string
	CustomerID       string
	DiscountType     string
	DiscountValue    float64
	DiscountReason   string
	DiscountAmount   float64
	Subtotal         float64
	TaxAmount        float64
	TaxBreakdownJSON string
	TaxSnapshotJSON  string
	ServiceCharge    float64
	PackagingCharge  float64
	DeliveryCharge   float64
	ChargesBreakdown string
	Total            float64
	RoundOff         float64
	PayableTotal     float64
	Items            []OrderItemInput
}

type OrderCreated struct {
	OrderID     int64
	OrderNumber string
	BillID      int64
	BillNumber  string
	Total       float64
	RoundOff    float64
}

func CreateOrder(input CreateOrderInput) (OrderCreated, error) {
	return createOrder(input, true)
}

// createOrder inserts an order and its items. withBill=false leaves the order
// without a bill, like FloCafe POST /api/orders (main/routes/orders.ts:2483);
// the bill is created later by GenerateBill (main/routes/bills.ts:761).
func createOrder(input CreateOrderInput, withBill bool) (OrderCreated, error) {
	db, err := store.Open()
	if err != nil {
		return OrderCreated{}, err
	}
	defer db.Close()
	productIDs := make([]string, len(input.Items))
	for i, it := range input.Items {
		productIDs[i] = it.ProductID
	}
	if err := checkMenuAccess(db, input.UserID, productIDs); err != nil {
		return OrderCreated{}, err
	}
	orderCols, err := store.ColumnSet(db, "orders")
	if err != nil {
		return OrderCreated{}, err
	}
	itemCols, err := store.ColumnSet(db, "order_items")
	if err != nil {
		return OrderCreated{}, err
	}
	billCols, err := store.ColumnSet(db, "bills")
	if err != nil {
		return OrderCreated{}, err
	}
	settings, err := store.ReadSettings(db)
	if err != nil {
		return OrderCreated{}, err
	}
	timezone := store.FirstNonEmpty(settings["timezone"], "UTC")
	date := store.DateStamp(timezone)
	orderPrefix := store.FirstNonEmpty(settings["order_number_prefix"], "ORD")
	orderReset := settings["order_number_reset_daily"] != "false"
	orderIncludeDate := settings["order_number_include_date"] != "false"
	orderBucket := "ALL"
	if orderReset {
		orderBucket = date
	}
	orderNumber, err := store.NextNumber(db, "orders", orderBucket, orderPrefix, date, orderIncludeDate)
	if err != nil {
		return OrderCreated{}, err
	}
	billNumber := ""
	if withBill {
		billPrefix := store.FirstNonEmpty(settings["invoice_number_prefix"], "INV")
		billIncludePeriod := settings["invoice_number_include_period"] != "false"
		billBucket := date
		if store.FirstNonEmpty(settings["invoice_number_reset_period"], "daily") == "never" {
			billBucket = "ALL"
		}
		billNumber, err = store.NextNumber(db, "bills", billBucket, billPrefix, date, billIncludePeriod)
		if err != nil {
			return OrderCreated{}, err
		}
	}

	if err := inventory.EnsureSchema(db); err != nil {
		return OrderCreated{}, err
	}
	customerID := strings.TrimSpace(input.CustomerID)
	if customerID != "" {
		// FloCafe main/routes/orders.ts:2475-2487 validates the selected customer.
		cols, _ := store.ColumnSet(db, "customers")
		q := `SELECT id FROM customers WHERE id = ? AND is_active = 1`
		if cols["anonymized_at"] {
			q += ` AND anonymized_at IS NULL`
		}
		var found string
		if err := db.QueryRow(q, customerID).Scan(&found); err != nil {
			return OrderCreated{}, fmt.Errorf("Selected customer is no longer available")
		}
	}
	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return OrderCreated{}, err
	}
	defer flows.Rollback(tx)
	var orderCustomer any
	if customerID != "" && orderCols["customer_id"] {
		orderCustomer = customerID
	}
	orderInsert := `INSERT INTO orders (order_number, table_id, type, subtotal, tax_amount,
		tax_breakdown, tax_snapshot, discount_amount, discount_type, discount_value, discount_reason,
		packaging_charge, delivery_charge, service_charge, round_off, total, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	orderArgs := []any{orderNumber, input.TableID, input.OrderType, input.Subtotal, input.TaxAmount,
		input.TaxBreakdownJSON, input.TaxSnapshotJSON, input.DiscountAmount, input.DiscountType, input.DiscountValue,
		nullableString(input.DiscountReason),
		input.PackagingCharge, input.DeliveryCharge, input.ServiceCharge, 0, input.Total, now, now}
	if orderCustomer != nil {
		orderInsert = `INSERT INTO orders (order_number, table_id, type, customer_id, subtotal, tax_amount,
			tax_breakdown, tax_snapshot, discount_amount, discount_type, discount_value, discount_reason,
			packaging_charge, delivery_charge, service_charge, round_off, total, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		orderArgs = append([]any{orderNumber, input.TableID, input.OrderType, orderCustomer}, orderArgs[3:]...)
	}
	res, err := tx.Exec(orderInsert, orderArgs...)
	if err != nil {
		return OrderCreated{}, fmt.Errorf("insert order: %w", err)
	}
	orderID, _ := res.LastInsertId()
	// FloCafe stores the creating staff on the order (main/routes/orders.ts:2551),
	// and the shift close reports staff sales from it.
	if input.UserID != "" && orderCols["user_id"] {
		if _, err := tx.Exec(`UPDATE orders SET user_id = ? WHERE id = ?`, input.UserID, orderID); err != nil {
			return OrderCreated{}, err
		}
	}
	if err := flows.Init(context.Background(), tx, flows.OrderFlow, orderID); err != nil {
		return OrderCreated{}, fmt.Errorf("init order: %w", err)
	}
	if input.TableID != "" && input.OrderType == "dine_in" {
		// FloCafe main/routes/orders.ts:2863-2867 marks a dine-in order's table occupied.
		if _, err := flows.TableOccupy(context.Background(), tx, input.TableID, now); err != nil {
			return OrderCreated{}, err
		}
	}
	if orderCols["charges_breakdown"] {
		_, _ = tx.Exec("UPDATE orders SET charges_breakdown = ?, round_off = ? WHERE id = ?", input.ChargesBreakdown, input.RoundOff, orderID)
	}
	for _, it := range input.Items {
		sale, err := inventory.ResolveSaleForItem(tx, it.ProductID, it.VariantID, float64(it.Quantity))
		if err != nil {
			return OrderCreated{}, err
		}
		itemID, err := insertOrderItemRow(tx, itemCols, orderID, it, sale.ProductID, sale.VariantID, sale.DeductedQuantity, now)
		if err != nil {
			return OrderCreated{}, err
		}
		if err := applyItemStockDeductions(tx, it, itemID, now); err != nil {
			return OrderCreated{}, err
		}
	}
	if !withBill {
		if err := flows.Commit(tx); err != nil {
			return OrderCreated{}, err
		}
		return OrderCreated{
			OrderID: orderID, OrderNumber: orderNumber,
			Total: input.PayableTotal, RoundOff: input.RoundOff,
		}, nil
	}
	var cols []string
	var marks []string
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
	add("customer_id", orderCustomer)
	add("subtotal", input.Subtotal)
	add("tax_amount", input.TaxAmount)
	add("tax_breakdown", input.TaxBreakdownJSON)
	add("tax_snapshot", input.TaxSnapshotJSON)
	add("discount_amount", input.DiscountAmount)
	add("discount_type", input.DiscountType)
	add("discount_value", input.DiscountValue)
	add("discount_reason", nullableString(input.DiscountReason))
	// FloCafe createOrSyncBillForOrder copies orders.coupon_code (bills.ts:1050); CreateOrder sets none.
	add("coupon_code", nil)
	add("delivery_charge", input.DeliveryCharge)
	add("packaging_charge", input.PackagingCharge)
	add("service_charge", input.ServiceCharge)
	add("charges_breakdown", input.ChargesBreakdown)
	add("round_off", input.RoundOff)
	add("total", input.PayableTotal)
	add("paid_amount", 0)
	add("balance", input.PayableTotal)
	add("payment_details", "")
	add("created_at", now)
	add("updated_at", now)
	q := "INSERT INTO bills (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(marks, ", ") + ")"
	bres, err := tx.Exec(q, args...)
	if err != nil {
		return OrderCreated{}, fmt.Errorf("insert bill: %w", err)
	}
	billID, _ := bres.LastInsertId()
	if err := flows.Init(context.Background(), tx, flows.BillFlow, billID); err != nil {
		return OrderCreated{}, fmt.Errorf("init bill: %w", err)
	}
	if err := flows.Commit(tx); err != nil {
		return OrderCreated{}, err
	}
	return OrderCreated{
		OrderID: orderID, OrderNumber: orderNumber,
		BillID: billID, BillNumber: billNumber,
		Total: input.PayableTotal, RoundOff: input.RoundOff,
	}, nil
}
