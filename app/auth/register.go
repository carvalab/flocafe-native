package auth

import "app/internal/fn"

func init() {
	fn.Register("app/auth", map[string]any{
		"listPinUsers": ListPinUsers,
		"signIn":       SignIn,
	})
}
