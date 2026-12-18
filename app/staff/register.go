package staff

import "app/internal/fn"

func init() {
	fn.Register("app/staff", map[string]any{
		"listStaff":          fn.Actor(ListStaffAs),
		"listApprovers":      fn.Actor(ListApproversAs),
		"saveStaff":          fn.Actor(SaveStaffAs),
		"setStaffActive":     fn.Actor(SetStaffActiveAs),
		"resetStaffPin":      fn.Actor(ResetStaffPINAs),
		"resetStaffPassword": fn.Actor(ResetStaffPasswordAs),
		"removeStaff":        fn.Actor(RemoveStaffAs),
		"getStaffHistory":    fn.Actor(StaffHistoryAs),
	})
}
