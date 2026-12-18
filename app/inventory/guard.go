package inventory

import "app/perm"

func ListSuppliesAs(actorID string, f SupplyFilter) ([]Supply, error) {
	if _, err := perm.Require(actorID, "inventory.view"); err != nil {
		return nil, err
	}
	return ListSupplies(f)
}

func SaveSupplyAs(actorID string, in SupplyInput) (Supply, error) {
	if _, err := perm.Require(actorID, "inventory.manage"); err != nil {
		return Supply{}, err
	}
	return SaveSupply(in)
}

func DeleteSupplyAs(actorID, id string) error {
	if _, err := perm.Require(actorID, "inventory.manage"); err != nil {
		return err
	}
	return DeleteSupply(id)
}

func RecordMovementAs(actorID string, in MovementInput) (Movement, error) {
	if _, err := perm.Require(actorID, "inventory.manage"); err != nil {
		return Movement{}, err
	}
	return RecordMovement(in)
}

func ListMovementsAs(actorID string, f MovementFilter) (MovementPage, error) {
	if _, err := perm.Require(actorID, "inventory.view"); err != nil {
		return MovementPage{}, err
	}
	return ListMovements(f)
}

func ExportSuppliesCSVAs(actorID string) (string, error) {
	if _, err := perm.Require(actorID, "catalog.import-export"); err != nil {
		return "", err
	}
	return ExportSuppliesCSV()
}

func ImportSuppliesAs(actorID, csv string, dryRun bool, reviewToken string) (ImportPlan, error) {
	if _, err := perm.Require(actorID, "catalog.import-export"); err != nil {
		return ImportPlan{}, err
	}
	return ImportSupplies(csv, dryRun, reviewToken)
}

func SuppliesTemplateAs(actorID string) string {
	if _, err := perm.Require(actorID, "catalog.import-export"); err != nil {
		return ""
	}
	return SuppliesTemplateCSV()
}

func GetRecipeAs(actorID, productID string) (*RecipeRecord, error) {
	if _, err := perm.Require(actorID, "inventory.view"); err != nil {
		return nil, err
	}
	return GetRecipeByProduct(productID)
}

func SaveRecipeAs(actorID string, in RecipeInput) (*RecipeRecord, error) {
	if _, err := perm.Require(actorID, "inventory.manage"); err != nil {
		return nil, err
	}
	return SaveRecipe(in)
}

func DeleteRecipeAs(actorID, productID string) error {
	if _, err := perm.Require(actorID, "inventory.manage"); err != nil {
		return err
	}
	return DeleteRecipe(productID)
}
