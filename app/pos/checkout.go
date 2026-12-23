package pos

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"app/catalog"
	"app/money"
	"app/perm"
	"app/store"
	"app/tax"
)

type CheckoutResult struct {
	OrderID             int64
	OrderNumber         string
	BillID              int64
	BillNumber          string
	Subtotal            float64
	TaxAmount           float64
	Total               float64
	Tendered            float64
	Change              float64
	TicketPath          string
	TicketBytes         int
	TaxBreakdown        []money.TaxBreakdown
	LoyaltyPointsEarned float64 `json:"loyaltyPointsEarned"`
}

func Checkout(input QuoteInput, tableID string, tableNumber string, tendered float64) (CheckoutResult, error) {
	return checkoutWithMethodActor("", input, tableID, tableNumber, "cash", 0, tendered)
}

// CheckoutWithMethod creates the order, records the payment and writes the ticket.
func CheckoutWithMethod(input QuoteInput, tableID string, tableNumber string, method string, paymentMethodID int64, tendered float64) (CheckoutResult, error) {
	return checkoutWithMethodActor("", input, tableID, tableNumber, method, paymentMethodID, tendered)
}

func checkoutWithMethodActor(actorID string, input QuoteInput, tableID string, tableNumber string, method string, paymentMethodID int64, tendered float64) (CheckoutResult, error) {
	qc, err := loadQuoteContext()
	if err != nil {
		return CheckoutResult{}, err
	}
	orderType := input.OrderType
	if orderType == "" {
		orderType = "dine_in"
	}
	result, err := computeQuote(qc, input)
	if err != nil {
		return CheckoutResult{}, err
	}
	if _, err := checkPOSDiscountApproval(actorID, qc, input); err != nil {
		return CheckoutResult{}, err
	}
	// Refuse short cash before the order exists, so a refused payment leaves no
	// pending order on the table. Same rule and message as PayBillWithMethod.
	if method == "cash" {
		factor := math.Pow(10, float64(tax.CurrencyDecimals(qc.settings["currency"])))
		if math.Round(tendered*factor) < math.Round(result.PayableTotal*factor) {
			return CheckoutResult{}, fmt.Errorf("cash tendered %.2f is less than total %.2f", tendered, result.PayableTotal)
		}
	}
	createInput, err := inputToCreate(qc, input, orderType, tableID, result, actorID)
	if err != nil {
		return CheckoutResult{}, err
	}
	created, err := CreateOrder(createInput)
	if err != nil {
		return CheckoutResult{}, err
	}
	if s := store.SettingsFromMap(qc.settings); s.KOTPrinting && s.AutoPrintKOT {
		_, _ = PrintKOT(created.OrderID, nil)
	}
	paid, err := payBillActor(actorID, created.BillID, method, paymentMethodID, tendered, input.CustomerID)
	if err != nil {
		return CheckoutResult{}, err
	}
	// Same builder as a reprint, so customer lines and the order banner match.
	_, bytes, err := TicketBytes(created.BillID)
	if err != nil {
		return CheckoutResult{}, err
	}
	ticketDir := os.Getenv("FLO_TICKET_DIR")
	if ticketDir == "" {
		ticketDir = filepath.Join("testdata", "tickets")
	}
	ticketPath := filepath.Join(ticketDir, created.BillNumber+".bin")
	ints := make([]int, len(bytes))
	for i, b := range bytes {
		ints[i] = int(b)
	}
	if err := PrintTicket(ticketPath, ints); err != nil {
		return CheckoutResult{}, err
	}
	paidTendered := tendered
	if method != "" && method != "cash" {
		paidTendered = result.PayableTotal
	}
	return CheckoutResult{
		OrderID: created.OrderID, OrderNumber: created.OrderNumber,
		BillID: created.BillID, BillNumber: created.BillNumber,
		Subtotal: result.Subtotal, TaxAmount: result.TaxAmount, Total: result.PayableTotal,
		Tendered: paidTendered, Change: paid.Change, TicketPath: ticketPath,
		TicketBytes: len(bytes), TaxBreakdown: result.TaxBreakdown,
		LoyaltyPointsEarned: paid.LoyaltyPointsEarned,
	}, nil
}

// checkPOSDiscountApproval mirrors the manager approval gate of FloCafe's
// order discount routes (main/routes/orders.ts:4920,5053).
func checkPOSDiscountApproval(actorID string, qc quoteContext, input QuoteInput) (string, error) {
	if input.OrderDiscountValue <= 0 {
		return "", nil
	}
	if actorID != "" {
		if _, err := perm.Require(actorID, "orders.discount.apply"); err != nil {
			return "", err
		}
	}
	if !strings.EqualFold(qc.settings["discount_requires_approval"], "true") {
		return "", nil
	}
	if strings.TrimSpace(input.ManagerPIN) == "" {
		return "", errors.New("Manager PIN required for discounts")
	}
	return requireManagerPin(input.ApproverID, input.ManagerPIN, "orders.discount.apply")
}

func inputToCreate(qc quoteContext, input QuoteInput, orderType, tableID string, result money.Result, actorID string) (CreateOrderInput, error) {
	out := CreateOrderInput{
		TableID: tableID, OrderType: orderType, CustomerID: input.CustomerID, UserID: actorID,
		Subtotal: result.Subtotal, TaxAmount: result.TaxAmount,
		TaxBreakdownJSON: mustJSON(result.TaxBreakdowns), TaxSnapshotJSON: result.TaxSnapshot,
		ServiceCharge: result.ServiceCharge, PackagingCharge: result.PackagingCharge,
		ChargesBreakdown: result.ChargesBreakdown,
		Total:            result.Total, RoundOff: result.RoundOff, PayableTotal: result.PayableTotal,
	}
	if input.OrderDiscountType != "" {
		out.DiscountType = input.OrderDiscountType
		out.DiscountValue = input.OrderDiscountValue
		out.DiscountAmount = result.OrderDiscount
		out.DiscountReason = input.OrderDiscountReason
	}
	db, err := store.Open()
	if err != nil {
		return out, err
	}
	defer db.Close()
	idx := 0
	for _, qi := range input.Items {
		if qi.Quantity <= 0 {
			continue
		}
		if idx >= len(result.Items) {
			break
		}
		it := result.Items[idx]
		idx++
		resolved, err := catalog.ResolveSelection(db, it.ProductID, qi.VariantID, qi.Addons, float64(qi.Quantity))
		if err != nil {
			return out, err
		}
		product := qc.products[it.ProductID]
		item := OrderItemInput{
			ProductID: it.ProductID, ProductName: it.Name, ProductSKU: product.SKU,
			UnitPrice: it.UnitPrice, Quantity: it.Quantity, Subtotal: it.Subtotal,
			TaxAmount: it.TaxAmount, TaxBreakdownJSON: mustJSON(it.TaxBreakdown),
			TaxSnapshotJSON: it.TaxSnapshot, TaxType: it.TaxType,
			DiscountAmount: it.ItemDiscount, Total: it.Total,
			SpecialInstructions: qi.SpecialInstructions,
		}
		if resolved.Variant != nil {
			item.VariantID = resolved.Variant.ID
			item.VariantSelectionJSON = variantSnapshotJSON(resolved.Variant)
		}
		for _, a := range resolved.Addons {
			item.Addons = append(item.Addons, OrderItemAddon{
				ID: a.ID, Name: a.Name, Price: a.Price, Quantity: a.Quantity,
				InventoryDeductedQuantity: a.InventoryDeductedQuantity,
			})
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	if b == nil || string(b) == "null" {
		return "[]"
	}
	return string(b)
}

type StartedOrder struct {
	OrderID     int64
	OrderNumber string
	BillID      int64
	BillNumber  string
	Subtotal    float64
	TaxAmount   float64
	Total       float64
	Decimals    int
}

// StartOrder saves the cart as an unpaid order and bill so a check can be split before payment.
func StartOrder(input QuoteInput, tableID string, tableNumber string) (StartedOrder, error) {
	return startOrderActor("", input, tableID, tableNumber)
}

func startOrderActor(actorID string, input QuoteInput, tableID string, tableNumber string) (StartedOrder, error) {
	qc, err := loadQuoteContext()
	if err != nil {
		return StartedOrder{}, err
	}
	orderType := input.OrderType
	if orderType == "" {
		orderType = "dine_in"
	}
	result, err := computeQuote(qc, input)
	if err != nil {
		return StartedOrder{}, err
	}
	if _, err := checkPOSDiscountApproval(actorID, qc, input); err != nil {
		return StartedOrder{}, err
	}
	createInput, err := inputToCreate(qc, input, orderType, tableID, result, actorID)
	if err != nil {
		return StartedOrder{}, err
	}
	created, err := createOrder(createInput, false)
	if err != nil {
		return StartedOrder{}, err
	}
	return StartedOrder{
		OrderID: created.OrderID, OrderNumber: created.OrderNumber,
		BillID: created.BillID, BillNumber: created.BillNumber,
		Subtotal: result.Subtotal, TaxAmount: result.TaxAmount,
		Total: result.PayableTotal, Decimals: result.Decimals,
	}, nil
}
