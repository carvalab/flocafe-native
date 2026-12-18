package catalog

import "app/perm"

func ListCatalogAs(actorID string) (Catalog, error) {
	if _, err := perm.Require(actorID, "catalog.view"); err != nil {
		return Catalog{}, err
	}
	return ListCatalog()
}

func SaveCategoryAs(actorID string, in CategoryInput) (Category, error) {
	if _, err := perm.Require(actorID, "catalog.manage"); err != nil {
		return Category{}, err
	}
	return SaveCategory(in)
}

func DeleteCategoryAs(actorID, id, action, reassignTo string) error {
	if _, err := perm.Require(actorID, "catalog.manage"); err != nil {
		return err
	}
	return DeleteCategoryAction(id, action, reassignTo)
}

func SaveProductAs(actorID string, in ProductInput) (Product, error) {
	if _, err := perm.Require(actorID, "catalog.manage"); err != nil {
		return Product{}, err
	}
	return SaveProduct(in)
}

func DeleteProductAs(actorID, id string) error {
	if _, err := perm.Require(actorID, "catalog.manage"); err != nil {
		return err
	}
	return DeleteProduct(id)
}
