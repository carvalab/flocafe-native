// Command pos-sort-write saves each POS sort setting through the MVP settings
// package, then records the raw catalog and the order the MVP POS returns.
// Used by scripts/pos-sort-roundtrip.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/pos"
	"app/settings"
	"app/store"
)

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

type rawCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type rawProduct struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type result struct {
	CategorySort     string        `json:"categorySort"`
	ItemSort         string        `json:"itemSort"`
	RawCategories    []rawCategory `json:"rawCategories"`
	RawProducts      []rawProduct  `json:"rawProducts"`
	SortedCategories []string      `json:"sortedCategories"`
	SortedProducts   []string      `json:"sortedProducts"`
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: pos-sort-write <out.json>")
		os.Exit(2)
	}
	cats, err := store.ListCategories()
	if err != nil {
		fail(err)
	}
	prods, err := store.ListProducts()
	if err != nil {
		fail(err)
	}
	rawCats := make([]rawCategory, len(cats))
	for i, c := range cats {
		rawCats[i] = rawCategory{ID: c.ID, Name: c.Name}
	}
	rawProds := make([]rawProduct, len(prods))
	for i, p := range prods {
		rawProds[i] = rawProduct{ID: p.ID, Name: p.Name, Price: p.Price}
	}
	var cases []result
	for _, cs := range []string{"saved", "name"} {
		for _, is := range []string{"saved", "name", "price_asc", "price_desc"} {
			if _, err := settings.SaveAppearance(settings.Appearance{
				ThemeMode: "system", OrdersLayout: "split", PosCategorySort: cs, PosItemSort: is,
			}); err != nil {
				fail(err)
			}
			sc, err := pos.ListPosCategories(ownerID)
			if err != nil {
				fail(err)
			}
			sp, err := pos.ListPosProducts(ownerID)
			if err != nil {
				fail(err)
			}
			r := result{CategorySort: cs, ItemSort: is, RawCategories: rawCats, RawProducts: rawProds}
			for _, c := range sc {
				r.SortedCategories = append(r.SortedCategories, c.ID)
			}
			for _, p := range sp {
				r.SortedProducts = append(r.SortedProducts, p.ID)
			}
			cases = append(cases, r)
		}
	}
	encoded, err := json.MarshalIndent(map[string]any{"cases": cases}, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(os.Args[1], append(encoded, '\n'), 0o644); err != nil {
		fail(err)
	}
}
