package customers

import "app/internal/fn"

func init() {
	fn.Register("app/customers", map[string]any{
		"listCustomers": fn.Actor(ListCustomersAs),
		"getCustomer":   fn.Actor(GetCustomerAs),
		"saveCustomer":  fn.Actor(SaveCustomerAs),
	})
}
