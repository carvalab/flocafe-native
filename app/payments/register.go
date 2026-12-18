package payments

import "app/internal/fn"

func init() {
	fn.Register("app/payments", map[string]any{
		"listPaymentMethods":  fn.Actor(ListAs),
		"savePaymentMethod":   fn.Actor(SaveAs),
		"deletePaymentMethod": fn.Actor(DeleteAs),
	})
}
