package refunds

import "app/internal/fn"

func init() {
	fn.Register("app/refunds", map[string]any{
		"createRefund": fn.Actor(Create),
		"listRefunds":  fn.Actor(ListByBill),
	})
}
