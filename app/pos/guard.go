package pos

import (
	"app/money"
	"app/perm"
)

func QuoteOrderAs(actorID string, input QuoteInput) (money.Result, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return money.Result{}, err
	}
	return QuoteOrder(input)
}

func CheckoutAs(actorID string, input QuoteInput, tableID, tableNumber string, tendered float64) (CheckoutResult, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return CheckoutResult{}, err
	}
	return checkoutWithMethodActor(actorID, input, tableID, tableNumber, "cash", 0, tendered)
}

func CheckoutWithMethodAs(actorID string, input QuoteInput, tableID, tableNumber, method string, paymentMethodID int64, tendered float64) (CheckoutResult, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return CheckoutResult{}, err
	}
	return checkoutWithMethodActor(actorID, input, tableID, tableNumber, method, paymentMethodID, tendered)
}

func CreateOrderAs(actorID string, input CreateOrderInput) (OrderCreated, error) {
	if _, err := perm.Require(actorID, "orders.create"); err != nil {
		return OrderCreated{}, err
	}
	if input.UserID == "" {
		input.UserID = actorID
	}
	return CreateOrder(input)
}

func StartOrderAs(actorID string, input QuoteInput, tableID, tableNumber string) (StartedOrder, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return StartedOrder{}, err
	}
	return startOrderActor(actorID, input, tableID, tableNumber)
}

func PayBillAs(actorID string, billID int64, tendered float64) (PaidBill, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return PaidBill{}, err
	}
	return payBillActor(actorID, billID, "cash", 0, tendered, "")
}

func PayBillWithMethodAs(actorID string, billID int64, method string, paymentMethodID int64, tendered float64) (PaidBill, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return PaidBill{}, err
	}
	return payBillActor(actorID, billID, method, paymentMethodID, tendered, "")
}

func PayBillWithCustomerAs(actorID string, billID int64, method string, paymentMethodID int64, tendered float64, customerID string) (PaidBill, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return PaidBill{}, err
	}
	return payBillActor(actorID, billID, method, paymentMethodID, tendered, customerID)
}

func GetBillAs(actorID string, billID int64) (PaidBill, error) {
	if _, err := perm.Require(actorID, "orders.read"); err != nil {
		return PaidBill{}, err
	}
	return GetBill(billID)
}

func PrintTicketAs(actorID, path string, data []int) error {
	if _, err := perm.Require(actorID, "printing.execute"); err != nil {
		return err
	}
	return PrintTicket(path, data)
}

func TicketPreviewAs(actorID string, billID int64) (string, error) {
	if _, err := perm.Require(actorID, "printing.execute"); err != nil {
		return "", err
	}
	return TicketPreview(billID)
}

func PrintKOTAs(actorID string, orderID int64, itemIDs []int64) (KOTResult, error) {
	if _, err := perm.Require(actorID, "printing.execute"); err != nil {
		return KOTResult{}, err
	}
	return PrintKOT(orderID, itemIDs)
}

func SendToKitchenAs(actorID string, input QuoteInput, tableID, tableNumber string, openOrderID int64) (KOTResult, error) {
	if _, err := perm.Require(actorID, "printing.execute"); err != nil {
		return KOTResult{}, err
	}
	return sendToKitchenActor(actorID, input, tableID, tableNumber, openOrderID)
}
