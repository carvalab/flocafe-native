package pos

import (
	"database/sql"
	"slices"
	"sort"
	"unicode"

	"app/perm"
	"app/store"
)

// naturalCompare is FloCafe's Intl.Collator(undefined, {numeric: true,
// sensitivity: 'base'}) (frontend/src/lib/pos-sort.ts:17): case-insensitive,
// digit runs compared as numbers.
func naturalCompare(a, b string) int {
	ar, br := []rune(a), []rune(b)
	i, j := 0, 0
	for i < len(ar) && j < len(br) {
		if unicode.IsDigit(ar[i]) && unicode.IsDigit(br[j]) {
			ei := i
			for ei < len(ar) && unicode.IsDigit(ar[ei]) {
				ei++
			}
			ej := j
			for ej < len(br) && unicode.IsDigit(br[ej]) {
				ej++
			}
			ai, bj := i, j
			for ai < ei && ar[ai] == '0' {
				ai++
			}
			for bj < ej && br[bj] == '0' {
				bj++
			}
			if ei-ai != ej-bj {
				if ei-ai < ej-bj {
					return -1
				}
				return 1
			}
			for k := 0; k < ei-ai; k++ {
				if ar[ai+k] != br[bj+k] {
					if ar[ai+k] < br[bj+k] {
						return -1
					}
					return 1
				}
			}
			i, j = ei, ej
			continue
		}
		ca, cb := unicode.ToLower(ar[i]), unicode.ToLower(br[j])
		if ca != cb {
			if ca < cb {
				return -1
			}
			return 1
		}
		i++
		j++
	}
	if i < len(ar) {
		return 1
	}
	if j < len(br) {
		return -1
	}
	return 0
}

// SortPosCategories keeps the saved order or sorts by name
// (frontend/src/lib/pos-sort.ts:20-23).
func SortPosCategories(in []store.Category, mode string) []store.Category {
	if mode != "name" {
		return in
	}
	out := append([]store.Category(nil), in...)
	sort.SliceStable(out, func(i, j int) bool { return naturalCompare(out[i].Name, out[j].Name) < 0 })
	return out
}

// SortPosProducts keeps the saved order, or sorts by name or price with name
// ties (frontend/src/lib/pos-sort.ts:25-38).
func SortPosProducts(in []store.Product, mode string) []store.Product {
	if mode == "saved" || (mode != "name" && mode != "price_asc" && mode != "price_desc") {
		return in
	}
	out := append([]store.Product(nil), in...)
	if mode == "name" {
		sort.SliceStable(out, func(i, j int) bool { return naturalCompare(out[i].Name, out[j].Name) < 0 })
		return out
	}
	desc := mode == "price_desc"
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Price, out[j].Price
		if a != b {
			if desc {
				return a > b
			}
			return a < b
		}
		return naturalCompare(out[i].Name, out[j].Name) < 0
	})
	return out
}

func posSortSettings(db *sql.DB) (category, item string) {
	category, item = "saved", "saved"
	m, err := store.ReadSettings(db)
	if err != nil {
		return category, item
	}
	if m["pos_category_sort"] == "name" {
		category = "name"
	}
	if m["pos_item_sort"] == "name" || m["pos_item_sort"] == "price_asc" || m["pos_item_sort"] == "price_desc" {
		item = m["pos_item_sort"]
	}
	return category, item
}

// ListPosCategories returns the POS category catalog in the saved order
// (main/lib/pos-sort.ts:17-28).
func ListPosCategories(actorID string) ([]store.Category, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return nil, err
	}
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	mode, _ := posSortSettings(db)
	allowed, err := allowedMenuCategories(db, actorID)
	db.Close()
	if err != nil {
		return nil, err
	}
	list, err := store.ListCategories()
	if err != nil {
		return nil, err
	}
	if allowed != nil {
		list = slices.DeleteFunc(list, func(c store.Category) bool { return !allowed[c.ID] })
	}
	return SortPosCategories(list, mode), nil
}

// ListPosProducts returns the POS product catalog in the saved order
// (main/lib/pos-sort.ts:17-28).
func ListPosProducts(actorID string) ([]store.Product, error) {
	if _, err := perm.Require(actorID, "pos.use"); err != nil {
		return nil, err
	}
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	_, mode := posSortSettings(db)
	allowed, err := allowedMenuCategories(db, actorID)
	db.Close()
	if err != nil {
		return nil, err
	}
	list, err := store.ListProducts()
	if err != nil {
		return nil, err
	}
	if allowed != nil {
		list = slices.DeleteFunc(list, func(p store.Product) bool { return !allowed[p.CategoryID] })
	}
	return SortPosProducts(list, mode), nil
}
