// Command catalog-write exercises the MVP catalog and payment packages on a DB
// copy and writes the values they saved. Used by scripts/catalog-roundtrip.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/catalog"
	"app/payments"
	"app/pos"
)

type result struct {
	Category               catalog.Category `json:"category"`
	Product                catalog.Product  `json:"product"`
	HiddenProduct          catalog.Product  `json:"hiddenProduct"`
	DeletedProductID       string           `json:"deletedProductID"`
	DeletedCategoryID      string           `json:"deletedCategoryID"`
	PaymentMethod          payments.Method  `json:"paymentMethod"`
	DeletedPaymentMethodID int64            `json:"deletedPaymentMethodID"`
	BillID                 int64            `json:"billID"`
	BillTotal              float64          `json:"billTotal"`
}

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return v
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: catalog-write <out.json>")
		os.Exit(2)
	}
	var out result

	cat := must(catalog.SaveCategory(catalog.CategoryInput{
		Name: "Roundtrip Starts", Description: "house", SortOrder: 7, Active: true,
	}))
	cat = must(catalog.SaveCategory(catalog.CategoryInput{
		ID: cat.ID, Name: "Roundtrip Category", Description: "house", SortOrder: 7, Active: true,
	}))
	out.Category = cat

	tempCat := must(catalog.SaveCategory(catalog.CategoryInput{Name: "Roundtrip Temp Cat", Active: true}))
	tempProd := must(catalog.SaveProduct(catalog.ProductInput{
		Name: "Roundtrip Temp Dish", Price: 10, CategoryID: tempCat.ID, Active: true,
	}))
	if err := catalog.DeleteProduct(tempProd.ID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := catalog.DeleteCategory(tempCat.ID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out.DeletedProductID = tempProd.ID
	out.DeletedCategoryID = tempCat.ID

	out.HiddenProduct = must(catalog.SaveProduct(catalog.ProductInput{
		Name: "Roundtrip Hidden Dish", Price: 20, CategoryID: cat.ID, Active: false,
	}))

	prod := must(catalog.SaveProduct(catalog.ProductInput{
		Name: "Roundtrip Dish", Description: "spiced", Price: 100.25, SKU: "RT-1",
		CategoryID: cat.ID, TaxCategoryID: "standard", TaxBehavior: "inclusive", Active: true,
		Variants: []catalog.VariantInput{{Name: "Large", SKU: "RT-L", Price: 120.5, Active: true}},
	}))
	variantID := prod.Variants[0].ID
	prod = must(catalog.SaveProduct(catalog.ProductInput{
		ID: prod.ID, Name: "Roundtrip Dish", Description: "spiced", Price: 149.5, SKU: "RT-2",
		CategoryID: cat.ID, TaxCategoryID: "standard", TaxBehavior: "exclusive", Active: true,
		Variants: []catalog.VariantInput{
			{ID: variantID, Name: "Large", SKU: "RT-L", Price: 155, Active: true},
			{Name: "Small", Price: 90, Active: true},
		},
	}))
	out.Product = prod

	method := must(payments.Save(payments.MethodInput{Name: "Roundtrip Starts", Active: true}))
	method = must(payments.Save(payments.MethodInput{
		ID: method.ID, Name: "Roundtrip Voucher", Active: true, SortOrder: 30,
	}))
	tempMethod := must(payments.Save(payments.MethodInput{Name: "Roundtrip Temp Pay", Active: true}))
	if err := payments.Delete(tempMethod.ID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out.PaymentMethod = method
	out.DeletedPaymentMethodID = tempMethod.ID

	created := must(pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in",
		Subtotal: 200, Total: 200, PayableTotal: 200,
	}))
	if _, err := pos.PayBillWithMethod(created.BillID, "custom", method.ID, 0); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out.BillID = created.BillID
	out.BillTotal = 200

	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[1], append(raw, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
