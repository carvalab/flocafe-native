package perm

import "app/internal/fn"

func init() {
	fn.Register("app/perm", map[string]any{
		"allowed":          fn.Actor(Allowed),
		"getRoleMatrix":    fn.Actor(GetRoleMatrixAs),
		"setRoleOverrides": fn.Actor(SetRoleOverridesAs),
		"getUserMatrix":    fn.Actor(GetUserMatrixAs),
		"setUserOverrides": fn.Actor(SetUserOverridesAs),
	})
}
