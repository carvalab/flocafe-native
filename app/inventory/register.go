package inventory

import "app/internal/fn"

func init() {
	fn.Register("app/inventory", map[string]any{
		"listSupplies":      fn.Actor(ListSuppliesAs),
		"saveSupply":        fn.Actor(SaveSupplyAs),
		"deleteSupply":      fn.Actor(DeleteSupplyAs),
		"recordMovement":    fn.Actor(RecordMovementAs),
		"listMovements":     fn.Actor(ListMovementsAs),
		"exportSuppliesCSV": fn.Actor(ExportSuppliesCSVAs),
		"importSupplies":    fn.Actor(ImportSuppliesAs),
		"suppliesTemplate":  fn.Actor(SuppliesTemplateAs),
		"getRecipe":         fn.Actor(GetRecipeAs),
		"saveRecipe":        fn.Actor(SaveRecipeAs),
		"deleteRecipe":      fn.Actor(DeleteRecipeAs),
	})
}
