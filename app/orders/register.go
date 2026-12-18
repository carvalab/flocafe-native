package orders

import "app/internal/fn"

func init() {
	fn.Register("app/orders", map[string]any{
		"listOrders":     fn.Actor(ListAs),
		"getOrder":       fn.Actor(DetailAs),
		"reprintTicket":  fn.Actor(ReprintAs),
		"listOpenOrders": fn.Actor(ListOpenOrders),
		"setItemStatus":  fn.Actor(SetItemStatus),
	})
}
