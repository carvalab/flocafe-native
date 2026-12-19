// Gallery cell types and the TSX module "app/gallerytest" for the gallery
// test (docs/spec/ux-polish.md slice A2). The seed implementation lives in
// gallery_seed_test.go; App.tsx never calls this module.
package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/core"
)

var galleryHooks struct {
	Seed         func(string) error
	Kitchen      func() ([]KitchenTicket, error)
	SetFontScale func(*core.Scope, float64)
}

func init() {
	tsx.RegisterFunctions("app/gallerytest", map[string]any{
		"seed": func(state string) error {
			if galleryHooks.Seed == nil {
				return nil
			}
			return galleryHooks.Seed(state)
		},
		"cells":          galleryCells,
		"galleryScreens": galleryScreens,
		"kitchenTickets": func() ([]KitchenTicket, error) {
			if galleryHooks.Kitchen == nil {
				return nil, nil
			}
			return galleryHooks.Kitchen()
		},
		"setFontScale": func(cx *core.Scope, scale float64) {
			if galleryHooks.SetFontScale != nil {
				galleryHooks.SetFontScale(cx, scale)
			}
		},
	})
}

// GalleryCell is one matrix cell: a screen, a data state, a window size and
// text scale, light or dark, and the presses that reach an in-task state.
type GalleryCell struct {
	Screen  string   `json:"screen"`
	State   string   `json:"state"`
	Width   int      `json:"width"`
	Height  int      `json:"height"`
	Scale   int      `json:"scale"`
	Scheme  string   `json:"scheme"`
	Actions []string `json:"actions"`
}

// galleryCells is the A2 matrix. It stays within 400 PNG per OS per run: 266
// matrix cells plus 90 old stems (app/zz-gallery.test.tsx).
func galleryCells() []GalleryCell {
	type size struct{ w, h, scale int }
	topScreens := galleryTopScreens()
	allScreens := append(append([]string{}, topScreens...), galleryOtherScreens()...)
	topSet := map[string]bool{}
	for _, s := range topScreens {
		topSet[s] = true
	}
	var cells []GalleryCell
	// 1440x900 is the showcase picture (zz-gallery-showcase.test.tsx).
	combos := []size{{1366, 768, 100}, {1024, 768, 100}, {1920, 1080, 100}, {1366, 768, 125}, {1366, 768, 150}, {1440, 900, 100}}
	for _, state := range []string{"dense", "empty", "error"} {
		for _, c := range combos {
			for _, screen := range allScreens {
				if state == "error" && !topSet[screen] {
					continue
				}
				if c != combos[0] && (state != "dense" || !topSet[screen]) {
					continue
				}
				for _, scheme := range []string{"light", "dark"} {
					cells = append(cells, GalleryCell{
						Screen: screen, State: state, Width: c.w, Height: c.h, Scale: c.scale, Scheme: scheme,
						Actions: galleryActions(screen, state),
					})
				}
			}
		}
	}
	return cells
}

func galleryActions(screen, state string) []string {
	if state != "dense" {
		return nil
	}
	products := make([]string, 0, 13)
	products = append(products, "id:table-1")
	for i := 1; i <= 12; i++ {
		products = append(products, fmt.Sprintf("id:product-prod-%03d", i))
	}
	switch screen {
	case "Pos":
		return products
	case "PosPay":
		return append(products, "id:pay")
	case "OrderDetail":
		return []string{"id:order-latest"}
	case "Tables":
		// The floor view: the showcase picture, and the narrow cards where long
		// product names overflow (D3).
		return []string{"id:tables-view-floor"}
	}
	return nil
}

// KitchenTicket is one ticket of the gallery kitchen hub: the seeded open
// kitchen tickets of the dense state, or none in the empty state.
type KitchenTicket struct {
	ID          int64         `json:"id"`
	OrderNumber string        `json:"orderNumber"`
	TableName   string        `json:"tableName"`
	OrderNotes  string        `json:"orderNotes"`
	CreatedAt   string        `json:"createdAt"`
	Items       []KitchenItem `json:"items"`
}

type KitchenItem struct {
	ID                  int64  `json:"id"`
	ProductName         string `json:"productName"`
	Quantity            int    `json:"quantity"`
	Status              string `json:"status"`
	SpecialInstructions string `json:"specialInstructions"`
}
