package kitchen

import "app/internal/fn"

func init() {
	fn.Register("app/kitchen", map[string]any{
		"listOrders":       fn.Actor(ListOrdersAs),
		"getDisplay":       fn.Actor(GetDisplayAs),
		"updateItemStatus": fn.Actor(UpdateItemStatusAs),
	})
}
