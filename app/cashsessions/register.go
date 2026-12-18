package cashsessions

import "app/internal/fn"

func init() {
	fn.Register("app/cashsessions", map[string]any{
		"openSession":    fn.Actor(Open),
		"closeSession":   fn.Actor(Close),
		"currentSession": fn.Actor(Current),
		"listMovements":  fn.Actor(ListMovements),
		"businessToday":  fn.Actor(BusinessToday),
		"recordMovement": fn.Actor(RecordMovement),
		"voidMovement":   fn.Actor(VoidMovement),
	})
}
