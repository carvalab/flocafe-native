package split

import "app/internal/fn"

func init() {
	fn.Register("app/split", map[string]any{
		"getCheck":          fn.Actor(GetCheckAs),
		"equalShares":       fn.Actor(EqualSharesAs),
		"planItems":         fn.Actor(PlanItemsAs),
		"splitCheck":        fn.Actor(SplitCheckAs),
		"payPart":           fn.Actor(PayPartAs),
		"payPartWithMethod": fn.Actor(PayPartWithMethodAs),
	})
}
