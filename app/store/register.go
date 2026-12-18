package store

import "app/internal/fn"

func init() {
	fn.Register("app/store", map[string]any{
		"listTables":     ListTables,
		"listCategories": ListCategories,
		"listProducts":   ListProducts,
		"getSettings":    GetSettings,
	})
}
