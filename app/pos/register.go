package pos

import "app/internal/fn"

func init() {
	fn.Register("app/pos", map[string]any{
		"quoteOrder":          fn.Actor(QuoteOrderAs),
		"checkout":            fn.Actor(CheckoutAs),
		"checkoutWithMethod":  fn.Actor(CheckoutWithMethodAs),
		"createOrder":         fn.Actor(CreateOrderAs),
		"startOrder":          fn.Actor(StartOrderAs),
		"payBill":             fn.Actor(PayBillAs),
		"payBillWithMethod":   fn.Actor(PayBillWithMethodAs),
		"payBillWithCustomer": fn.Actor(PayBillWithCustomerAs),
		"getBill":             fn.Actor(GetBillAs),
		"generateBill":        fn.Actor(GenerateBill),
		"printTicket":         fn.Actor(PrintTicketAs),
		"ticketPreview":       fn.Actor(TicketPreviewAs),
		"printKOT":            fn.Actor(PrintKOTAs),
		"sendToKitchen":       fn.Actor(SendToKitchenAs),
		"applyOrderDiscount":  fn.Actor(ApplyOrderDiscount),
		"applyItemDiscount":   fn.Actor(ApplyItemDiscount),
		"removeOrderItem":     fn.Actor(RemoveOrderItem),
		"cancelOrder":         fn.Actor(CancelOrder),
		"listPosCategories":   fn.Actor(ListPosCategories),
		"listPosProducts":     fn.Actor(ListPosProducts),
	})
}
