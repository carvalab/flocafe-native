package inventory

import (
	"strings"
	"testing"

	"app/internal/testdb"
	"app/store"
)

func seedRecipeFixture(t *testing.T) (beansID, milkID string) {
	t.Helper()
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := EnsureSchema(db); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`DELETE FROM recipe_items`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM recipes`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM supplies`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO supplies (id, name, base_unit, stock_quantity, is_active, created_at, updated_at)
		VALUES ('sup-rec-beans', 'Beans', 'g', 1000, 1, datetime('now'), datetime('now')),
		('sup-rec-milk', 'Milk', 'ml', 5000, 1, datetime('now'), datetime('now')),
		('sup-rec-gone', 'Gone', 'g', 10, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE supplies SET deleted_at = datetime('now') WHERE id = 'sup-rec-gone'`); err != nil {
		t.Fatal(err)
	}
	return "sup-rec-beans", "sup-rec-milk"
}

func TestSaveRecipeValidationMatchesFloCafe(t *testing.T) {
	testdb.Copy(t)
	beans, milk := seedRecipeFixture(t)
	good := []RecipeItemInput{{SupplyID: beans, Quantity: 18, Unit: "g"}}
	cases := []struct {
		name  string
		input RecipeInput
		want  string
	}{
		{"product_missing", RecipeInput{Items: good}, "product_id is required"},
		{"product_unknown", RecipeInput{ProductID: "prod-nope", Items: good}, "Product not found"},
		{"items_missing", RecipeInput{ProductID: "prod-demo-butter-chicken"}, "items must contain at least one supply"},
		{"supply_id_missing", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{Quantity: 18, Unit: "g"}}}, "each item requires a supply_id"},
		{"duplicate_supply", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: beans, Quantity: 18, Unit: "g"}, {SupplyID: beans, Quantity: 2, Unit: "g"}}},
			"duplicate supply_id in recipe"},
		{"supply_missing", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: "sup-nope", Quantity: 1, Unit: "g"}}}, "Supply sup-nope not found"},
		{"supply_soft_deleted", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: "sup-rec-gone", Quantity: 1, Unit: "g"}}}, "Supply sup-rec-gone not found"},
		{"quantity_zero", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: beans, Quantity: 0, Unit: "g"}}}, "item.quantity must be greater than zero"},
		{"quantity_negative", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: beans, Quantity: -3, Unit: "g"}}}, "item.quantity must be greater than zero"},
		{"unit_invalid", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: beans, Quantity: 1, Unit: "cup"}}}, "item.unit must be one of: each, g, kg, ml, l"},
		{"unit_invalid_blank", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: beans, Quantity: 1, Unit: ""}}}, "item.unit must be one of: each, g, kg, ml, l"},
		{"dimension_mismatch", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: beans, Quantity: 1, Unit: "ml"}}}, "Cannot convert between units of different dimensions (ml → g)"},
		{"yield_zero", RecipeInput{ProductID: "prod-demo-butter-chicken", Items: good, YieldQuantity: floatPtr(0)},
			"yield_quantity must be greater than zero"},
		{"yield_negative", RecipeInput{ProductID: "prod-demo-butter-chicken", Items: good, YieldQuantity: floatPtr(-1)},
			"yield_quantity must be greater than zero"},
		{"milk_to_mass", RecipeInput{ProductID: "prod-demo-butter-chicken",
			Items: []RecipeItemInput{{SupplyID: milk, Quantity: 1, Unit: "kg"}}}, "Cannot convert between units of different dimensions (kg → ml)"},
	}
	for _, c := range cases {
		_, err := SaveRecipe(c.input)
		if err == nil || err.Error() != c.want {
			t.Fatalf("%s: error = %v, want %q", c.name, err, c.want)
		}
	}
}

func TestSaveRecipeReplacesItemsAndReadsBack(t *testing.T) {
	testdb.Copy(t)
	beans, milk := seedRecipeFixture(t)
	saved, err := SaveRecipe(RecipeInput{
		ProductID: "prod-demo-butter-chicken",
		Items: []RecipeItemInput{
			{SupplyID: beans, Quantity: 18, Unit: "g"},
			{SupplyID: milk, Quantity: 0.4, Unit: "l"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(saved.ID, "rcp_") || !saved.IsActive || saved.YieldQuantity != 1 {
		t.Fatalf("recipe = %+v", saved)
	}
	if len(saved.Items) != 2 {
		t.Fatalf("items = %+v", saved.Items)
	}
	item := func(id string) RecipeItem {
		for _, it := range saved.Items {
			if it.SupplyID == id {
				return it
			}
		}
		t.Fatalf("item %s missing from %+v", id, saved.Items)
		return RecipeItem{}
	}
	if beansItem := item(beans); beansItem.SupplyName != "Beans" || beansItem.QuantityInBase != 18 {
		t.Fatalf("beans item = %+v", beansItem)
	}
	if milkItem := item(milk); milkItem.QuantityInBase != 400 || milkItem.BaseUnit != "ml" {
		t.Fatalf("litres must convert to base ml: %+v", milkItem)
	}

	again, err := SaveRecipe(RecipeInput{
		ProductID:     "prod-demo-butter-chicken",
		YieldQuantity: floatPtr(4),
		IsActive:      boolPtr(false),
		Items:         []RecipeItemInput{{SupplyID: beans, Quantity: 72, Unit: "g"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != saved.ID || again.YieldQuantity != 4 || again.IsActive {
		t.Fatalf("second save must update the same recipe: %+v", again)
	}
	if len(again.Items) != 1 {
		t.Fatalf("items must be replaced, got %+v", again.Items)
	}
	got, err := GetRecipeByProduct("prod-demo-butter-chicken")
	if err != nil || got == nil || len(got.Items) != 1 || got.Items[0].Quantity != 72 {
		t.Fatalf("read back = %+v, %v", got, err)
	}
	none, err := GetRecipeByProduct("prod-demo-butter-chicken-2")
	if err != nil || none != nil {
		t.Fatalf("product without recipe = %+v, %v", none, err)
	}
}

func TestDeleteRecipeRemovesRecipeAndItems(t *testing.T) {
	testdb.Copy(t)
	beans, _ := seedRecipeFixture(t)
	if _, err := SaveRecipe(RecipeInput{ProductID: "prod-demo-butter-chicken",
		Items: []RecipeItemInput{{SupplyID: beans, Quantity: 18, Unit: "g"}}}); err != nil {
		t.Fatal(err)
	}
	if err := DeleteRecipe("prod-demo-butter-chicken"); err != nil {
		t.Fatal(err)
	}
	if got, err := GetRecipeByProduct("prod-demo-butter-chicken"); err != nil || got != nil {
		t.Fatalf("recipe after delete = %+v, %v", got, err)
	}
	if err := DeleteRecipe("prod-demo-butter-chicken"); err == nil || err.Error() != "Recipe not found" {
		t.Fatalf("second delete error = %v", err)
	}
}

func floatPtr(v float64) *float64 { return &v }
func boolPtr(v bool) *bool        { return &v }
