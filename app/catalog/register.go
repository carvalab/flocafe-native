package catalog

import "app/internal/fn"

func init() {
	fn.Register("app/catalog", map[string]any{
		"listCatalog":       fn.Actor(ListCatalogAs),
		"saveCategory":      fn.Actor(SaveCategoryAs),
		"deleteCategory":    fn.Actor(DeleteCategoryAs),
		"saveProduct":       fn.Actor(SaveProductAs),
		"deleteProduct":     fn.Actor(DeleteProductAs),
		"getProductOptions": fn.Actor(GetProductOptionsAs),
	})
}
