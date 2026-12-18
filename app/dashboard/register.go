package dashboard

import "app/internal/fn"

func init() {
	fn.Register("app/dashboard", map[string]any{
		"getDashboard": fn.Actor(GetAs),
	})
}
