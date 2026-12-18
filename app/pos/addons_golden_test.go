package pos

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"app/catalog"
	"app/store"
)

type addonsGoldenFile struct {
	Cases []struct {
		ID     string `json:"id"`
		Pack   string `json:"pack"`
		Tenant struct {
			Country      string `json:"country"`
			BusinessType string `json:"businessType"`
			StateCode    string `json:"stateCode"`
			Currency     string `json:"currency"`
			TaxesEnabled bool   `json:"taxesEnabled"`
		} `json:"tenant"`
		OrderType string `json:"orderType"`
		Products  []struct {
			ID            string  `json:"id"`
			Name          string  `json:"name"`
			Price         float64 `json:"price"`
			CategoryID    string  `json:"categoryId"`
			TaxCategoryID string  `json:"taxCategoryId"`
			TaxBehavior   string  `json:"taxBehavior"`
		} `json:"products"`
		Variants []struct {
			ID             string  `json:"id"`
			ProductID      string  `json:"productId"`
			Name           string  `json:"name"`
			SKU            *string `json:"sku"`
			Price          float64 `json:"price"`
			Active         bool    `json:"active"`
			SortOrder      int     `json:"sortOrder"`
			TrackInventory bool    `json:"trackInventory"`
			StockQuantity  float64 `json:"stockQuantity"`
		} `json:"variants"`
		AddonGroups []struct {
			ID            string `json:"id"`
			Name          string `json:"name"`
			Required      bool   `json:"required"`
			MinSelection  int    `json:"minSelection"`
			MaxSelection  int    `json:"maxSelection"`
			AllowMultiple bool   `json:"allowMultiple"`
			SortOrder     int    `json:"sortOrder"`
			Active        bool   `json:"active"`
		} `json:"addonGroups"`
		Addons []struct {
			ID                       string  `json:"id"`
			GroupID                  string  `json:"groupId"`
			Name                     string  `json:"name"`
			Price                    float64 `json:"price"`
			MaxQuantity              *int    `json:"maxQuantity"`
			Active                   bool    `json:"active"`
			SortOrder                int     `json:"sortOrder"`
			TaxCategoryID            *string `json:"taxCategoryId"`
			TaxBehavior              string  `json:"taxBehavior"`
			InheritParentTaxCategory bool    `json:"inheritParentTaxCategory"`
			TrackInventory           bool    `json:"trackInventory"`
			StockQuantity            float64 `json:"stockQuantity"`
		} `json:"addons"`
		Links []struct {
			ProductID string `json:"productId"`
			GroupID   string `json:"groupId"`
		} `json:"links"`
		Items []struct {
			ProductID string `json:"productId"`
			Quantity  int    `json:"quantity"`
			VariantID string `json:"variantId"`
			Addons    []struct {
				ID       string `json:"id"`
				Quantity *int   `json:"quantity"`
			} `json:"addons"`
		} `json:"items"`
		Expected struct {
			Order struct {
				Subtotal       float64 `json:"subtotal"`
				TaxAmount      float64 `json:"taxAmount"`
				DiscountAmount float64 `json:"discountAmount"`
				Total          float64 `json:"total"`
				RoundOff       float64 `json:"roundOff"`
				Status         string  `json:"status"`
			} `json:"order"`
			Bill struct {
				Subtotal       float64 `json:"subtotal"`
				TaxAmount      float64 `json:"taxAmount"`
				DiscountAmount float64 `json:"discountAmount"`
				Total          float64 `json:"total"`
				Balance        float64 `json:"balance"`
				RoundOff       float64 `json:"roundOff"`
			} `json:"bill"`
			Items []struct {
				ProductID        string          `json:"productId"`
				VariantID        *string         `json:"variantId"`
				VariantSelection json.RawMessage `json:"variantSelection"`
				UnitPrice        float64         `json:"unitPrice"`
				Quantity         int             `json:"quantity"`
				Subtotal         float64         `json:"subtotal"`
				TaxAmount        float64         `json:"taxAmount"`
				DiscountAmount   float64         `json:"discountAmount"`
				Total            float64         `json:"total"`
				Addons           []struct {
					AddonID                   *string `json:"addonId"`
					Name                      string  `json:"name"`
					Price                     float64 `json:"price"`
					Quantity                  int     `json:"quantity"`
					InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
				} `json:"addons"`
			} `json:"items"`
			Inventory struct {
				ItemInventory []struct {
					InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
					InventoryProductID        *string `json:"inventoryProductId"`
					InventoryVariantID        *string `json:"inventoryVariantId"`
					Movements                 []struct {
						ProductID     *string `json:"product_id"`
						VariantID     *string `json:"variant_id"`
						AddonID       *string `json:"addon_id"`
						QuantityDelta float64 `json:"quantity_delta"`
						MovementType  string  `json:"movement_type"`
						StockAfter    float64 `json:"stock_after"`
						ReferenceID   *string `json:"reference_id"`
						Reason        *string `json:"reason"`
					} `json:"movements"`
				} `json:"itemInventory"`
				VariantStocks []struct {
					ID            string  `json:"id"`
					StockQuantity float64 `json:"stockQuantity"`
				} `json:"variantStocks"`
				AddonStocks []struct {
					ID            string  `json:"id"`
					StockQuantity float64 `json:"stockQuantity"`
				} `json:"addonStocks"`
				AddonDeducted []struct {
					AddonID                   *string `json:"addonId"`
					InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
				} `json:"addonDeducted"`
			} `json:"inventory"`
		} `json:"expected"`
	} `json:"cases"`
}

func ensureAddonFixtureTables(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS product_variants (
		id TEXT PRIMARY KEY,
		product_id TEXT NOT NULL,
		name TEXT NOT NULL,
		sku TEXT,
		barcode TEXT,
		price REAL NOT NULL,
		online_price REAL DEFAULT NULL,
		cost_price REAL DEFAULT NULL,
		track_inventory INTEGER DEFAULT 0,
		stock_quantity REAL DEFAULT 0,
		low_stock_threshold REAL DEFAULT NULL,
		inventory_product_id TEXT DEFAULT NULL,
		inventory_deduction_quantity REAL DEFAULT 1,
		recipe_multiplier REAL NOT NULL DEFAULT 1,
		is_active INTEGER DEFAULT 1,
		sort_order INTEGER DEFAULT 0,
		archived_at TEXT DEFAULT NULL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		t.Fatal(err)
	}
}

func seedAddonsGoldenCase(t *testing.T, db *sql.DB, c struct {
	ID     string `json:"id"`
	Pack   string `json:"pack"`
	Tenant struct {
		Country      string `json:"country"`
		BusinessType string `json:"businessType"`
		StateCode    string `json:"stateCode"`
		Currency     string `json:"currency"`
		TaxesEnabled bool   `json:"taxesEnabled"`
	} `json:"tenant"`
	OrderType string `json:"orderType"`
	Products  []struct {
		ID            string  `json:"id"`
		Name          string  `json:"name"`
		Price         float64 `json:"price"`
		CategoryID    string  `json:"categoryId"`
		TaxCategoryID string  `json:"taxCategoryId"`
		TaxBehavior   string  `json:"taxBehavior"`
	} `json:"products"`
	Variants []struct {
		ID             string  `json:"id"`
		ProductID      string  `json:"productId"`
		Name           string  `json:"name"`
		SKU            *string `json:"sku"`
		Price          float64 `json:"price"`
		Active         bool    `json:"active"`
		SortOrder      int     `json:"sortOrder"`
		TrackInventory bool    `json:"trackInventory"`
		StockQuantity  float64 `json:"stockQuantity"`
	} `json:"variants"`
	AddonGroups []struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		Required      bool   `json:"required"`
		MinSelection  int    `json:"minSelection"`
		MaxSelection  int    `json:"maxSelection"`
		AllowMultiple bool   `json:"allowMultiple"`
		SortOrder     int    `json:"sortOrder"`
		Active        bool   `json:"active"`
	} `json:"addonGroups"`
	Addons []struct {
		ID                       string  `json:"id"`
		GroupID                  string  `json:"groupId"`
		Name                     string  `json:"name"`
		Price                    float64 `json:"price"`
		MaxQuantity              *int    `json:"maxQuantity"`
		Active                   bool    `json:"active"`
		SortOrder                int     `json:"sortOrder"`
		TaxCategoryID            *string `json:"taxCategoryId"`
		TaxBehavior              string  `json:"taxBehavior"`
		InheritParentTaxCategory bool    `json:"inheritParentTaxCategory"`
		TrackInventory           bool    `json:"trackInventory"`
		StockQuantity            float64 `json:"stockQuantity"`
	} `json:"addons"`
	Links []struct {
		ProductID string `json:"productId"`
		GroupID   string `json:"groupId"`
	} `json:"links"`
	Items []struct {
		ProductID string `json:"productId"`
		Quantity  int    `json:"quantity"`
		VariantID string `json:"variantId"`
		Addons    []struct {
			ID       string `json:"id"`
			Quantity *int   `json:"quantity"`
		} `json:"addons"`
	} `json:"items"`
	Expected struct {
		Order struct {
			Subtotal       float64 `json:"subtotal"`
			TaxAmount      float64 `json:"taxAmount"`
			DiscountAmount float64 `json:"discountAmount"`
			Total          float64 `json:"total"`
			RoundOff       float64 `json:"roundOff"`
			Status         string  `json:"status"`
		} `json:"order"`
		Bill struct {
			Subtotal       float64 `json:"subtotal"`
			TaxAmount      float64 `json:"taxAmount"`
			DiscountAmount float64 `json:"discountAmount"`
			Total          float64 `json:"total"`
			Balance        float64 `json:"balance"`
			RoundOff       float64 `json:"roundOff"`
		} `json:"bill"`
		Items []struct {
			ProductID        string          `json:"productId"`
			VariantID        *string         `json:"variantId"`
			VariantSelection json.RawMessage `json:"variantSelection"`
			UnitPrice        float64         `json:"unitPrice"`
			Quantity         int             `json:"quantity"`
			Subtotal         float64         `json:"subtotal"`
			TaxAmount        float64         `json:"taxAmount"`
			DiscountAmount   float64         `json:"discountAmount"`
			Total            float64         `json:"total"`
			Addons           []struct {
				AddonID                   *string `json:"addonId"`
				Name                      string  `json:"name"`
				Price                     float64 `json:"price"`
				Quantity                  int     `json:"quantity"`
				InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
			} `json:"addons"`
		} `json:"items"`
		Inventory struct {
			ItemInventory []struct {
				InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
				InventoryProductID        *string `json:"inventoryProductId"`
				InventoryVariantID        *string `json:"inventoryVariantId"`
				Movements                 []struct {
					ProductID     *string `json:"product_id"`
					VariantID     *string `json:"variant_id"`
					AddonID       *string `json:"addon_id"`
					QuantityDelta float64 `json:"quantity_delta"`
					MovementType  string  `json:"movement_type"`
					StockAfter    float64 `json:"stock_after"`
					ReferenceID   *string `json:"reference_id"`
					Reason        *string `json:"reason"`
				} `json:"movements"`
			} `json:"itemInventory"`
			VariantStocks []struct {
				ID            string  `json:"id"`
				StockQuantity float64 `json:"stockQuantity"`
			} `json:"variantStocks"`
			AddonStocks []struct {
				ID            string  `json:"id"`
				StockQuantity float64 `json:"stockQuantity"`
			} `json:"addonStocks"`
			AddonDeducted []struct {
				AddonID                   *string `json:"addonId"`
				InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
			} `json:"addonDeducted"`
		} `json:"inventory"`
	} `json:"expected"`
}) {
	t.Helper()
	for _, p := range c.Products {
		if _, err := db.Exec(`DELETE FROM products WHERE id = ?`, p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO products (id, category_id, name, price, is_active, tax_category_id, tax_behavior, tax_type, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, ?, ?, 'exclusive', datetime('now'), datetime('now'))`,
			p.ID, p.CategoryID, p.Name, p.Price, p.TaxCategoryID, p.TaxBehavior); err != nil {
			t.Fatal(err)
		}
	}
	for _, v := range c.Variants {
		var sku any
		if v.SKU != nil {
			sku = *v.SKU
		}
		if _, err := db.Exec(`INSERT INTO product_variants (id, product_id, name, sku, price,
			track_inventory, stock_quantity, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
			v.ID, v.ProductID, v.Name, sku, v.Price, boolInt(v.TrackInventory), v.StockQuantity,
			boolInt(v.Active), v.SortOrder); err != nil {
			t.Fatal(err)
		}
	}
	for _, g := range c.AddonGroups {
		if _, err := db.Exec(`INSERT INTO addon_groups (id, name, description, is_required, min_selection,
			max_selection, allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, NULL, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
			g.ID, g.Name, boolInt(g.Required), g.MinSelection, g.MaxSelection,
			boolInt(g.AllowMultiple), boolInt(g.Active), g.SortOrder); err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range c.Addons {
		names := []string{"id", "addon_group_id", "name", "price", "is_active", "sort_order", "created_at", "updated_at",
			"max_quantity", "track_inventory", "stock_quantity"}
		vals := []any{a.ID, a.GroupID, a.Name, a.Price, boolInt(a.Active), a.SortOrder, "2026-01-01 00:00:00", "2026-01-01 00:00:00",
			a.MaxQuantity, boolInt(a.TrackInventory), a.StockQuantity}
		marks := ""
		for i := range names {
			if i > 0 {
				marks += ", "
			}
			marks += "?"
		}
		if _, err := db.Exec(`INSERT INTO addons (`+joinStrings(names)+`) VALUES (`+marks+`)`, vals...); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range c.Links {
		if _, err := db.Exec(`INSERT INTO addon_group_product (product_id, addon_group_id) VALUES (?, ?)`,
			l.ProductID, l.GroupID); err != nil {
			t.Fatal(err)
		}
	}
}

func joinStrings(items []string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func TestGoldenAddonsMatchFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-addons.json"))
	if err != nil {
		t.Fatal(err)
	}
	var gf addonsGoldenFile
	if err := json.Unmarshal(raw, &gf); err != nil {
		t.Fatal(err)
	}
	if len(gf.Cases) < 5 {
		t.Fatalf("golden has %d cases, want 5+", len(gf.Cases))
	}
	dbFile := copyGoldenDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active, created_at, updated_at)
		VALUES ('golden-owner', 'Golden Owner', 'go@test.local', 'x', 'owner', NULL, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	ensureAddonFixtureTables(t, db)
	if _, err := db.Exec(`INSERT OR IGNORE INTO categories (id, name, slug, sort_order, is_active, created_at, updated_at)
		VALUES ('cat-addons', 'Addons', 'addons', 99, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	itemCols, err := store.ColumnSet(db, "order_items")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range gf.Cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			set := func(k, v string) {
				if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
					ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v); err != nil {
					t.Fatal(err)
				}
			}
			set("country", c.Tenant.Country)
			set("business_type", "restaurant")
			set("currency", c.Tenant.Currency)
			set("currency_symbol", "")
			if c.Tenant.TaxesEnabled {
				set("taxes_enabled", "true")
			} else {
				set("taxes_enabled", "false")
			}
			set("custom_charges", "[]")
			set("discount_mode", "both")
			set("split_checks_enabled", "true")
			installPackForTest(t, db, dbFile, c.Pack, c.Tenant.Country)
			seedAddonsGoldenCase(t, db, c)

			var qItems []QuoteItem
			for _, it := range c.Items {
				qi := QuoteItem{ProductID: it.ProductID, Quantity: it.Quantity, VariantID: it.VariantID}
				for _, a := range it.Addons {
					qi.Addons = append(qi.Addons, catalog.AddonSelection{ID: a.ID, Quantity: a.Quantity})
				}
				qItems = append(qItems, qi)
			}
			input := QuoteInput{Items: qItems, OrderType: c.OrderType}
			qc, err := loadQuoteContext()
			if err != nil {
				t.Fatal(err)
			}
			res, err := computeQuote(qc, input)
			if err != nil {
				t.Fatal(err)
			}
			createInput, err := inputToCreate(qc, input, c.OrderType, "", res, "")
			if err != nil {
				t.Fatal(err)
			}
			created, err := CreateOrder(createInput)
			if err != nil {
				t.Fatal(err)
			}
			decimals := 2
			var os1, ot, oda, ototal, oro float64
			var ost string
			if err := db.QueryRow(`SELECT COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0),
				COALESCE(total,0), COALESCE(round_off,0), COALESCE(status,'')
				FROM orders WHERE id = ?`, created.OrderID).Scan(&os1, &ot, &oda, &ototal, &oro, &ost); err != nil {
				t.Fatal(err)
			}
			w := c.Expected.Order
			if fmtMoney(os1, decimals) != fmtMoney(w.Subtotal, decimals) ||
				fmtMoney(ot, decimals) != fmtMoney(w.TaxAmount, decimals) ||
				fmtMoney(oda, decimals) != fmtMoney(w.DiscountAmount, decimals) ||
				fmtMoney(ototal, decimals) != fmtMoney(w.Total, decimals) ||
				fmtMoney(oro, decimals) != fmtMoney(w.RoundOff, decimals) || ost != w.Status {
				t.Errorf("order = subtotal %s tax %s discount %s total %s roundoff %s status %q; want %+v",
					fmtMoney(os1, decimals), fmtMoney(ot, decimals), fmtMoney(oda, decimals),
					fmtMoney(ototal, decimals), fmtMoney(oro, decimals), ost, w)
			}
			var bs, bt, bda, btotal, bbal, bro float64
			if err := db.QueryRow(`SELECT COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0),
				COALESCE(total,0), COALESCE(balance,0), COALESCE(round_off,0) FROM bills WHERE id = ?`, created.BillID).
				Scan(&bs, &bt, &bda, &btotal, &bbal, &bro); err != nil {
				t.Fatal(err)
			}
			wb := c.Expected.Bill
			if fmtMoney(bs, decimals) != fmtMoney(wb.Subtotal, decimals) ||
				fmtMoney(bt, decimals) != fmtMoney(wb.TaxAmount, decimals) ||
				fmtMoney(bda, decimals) != fmtMoney(wb.DiscountAmount, decimals) ||
				fmtMoney(btotal, decimals) != fmtMoney(wb.Total, decimals) ||
				fmtMoney(bbal, decimals) != fmtMoney(wb.Balance, decimals) ||
				fmtMoney(bro, decimals) != fmtMoney(wb.RoundOff, decimals) {
				t.Errorf("bill = subtotal %s tax %s discount %s total %s balance %s roundoff %s; want %+v",
					fmtMoney(bs, decimals), fmtMoney(bt, decimals), fmtMoney(bda, decimals),
					fmtMoney(btotal, decimals), fmtMoney(bbal, decimals), fmtMoney(bro, decimals), wb)
			}
			rows, err := db.Query(`SELECT id, COALESCE(product_id,''), COALESCE(unit_price,0), COALESCE(quantity,0),
				COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0), COALESCE(total,0),
				COALESCE(variant_selection,'') FROM order_items WHERE order_id = ? ORDER BY id`, created.OrderID)
			if err != nil {
				t.Fatal(err)
			}
			type gotItem struct {
				id                          int64
				pid                         string
				unit, sub, tax, disc, total float64
				qty                         int
				variantSelection            string
				variantID                   string
			}
			var got []gotItem
			for rows.Next() {
				var g gotItem
				if err := rows.Scan(&g.id, &g.pid, &g.unit, &g.qty, &g.sub, &g.tax, &g.disc, &g.total, &g.variantSelection); err != nil {
					t.Fatal(err)
				}
				if itemCols["variant_id"] {
					_ = db.QueryRow(`SELECT COALESCE(variant_id,'') FROM order_items WHERE id = ?`, g.id).Scan(&g.variantID)
				}
				got = append(got, g)
			}
			rows.Close()
			if len(got) != len(c.Expected.Items) {
				t.Fatalf("items = %d, want %d", len(got), len(c.Expected.Items))
			}
			for i, want := range c.Expected.Items {
				g := got[i]
				if g.pid != want.ProductID ||
					fmtMoney(g.unit, decimals) != fmtMoney(want.UnitPrice, decimals) ||
					g.qty != want.Quantity ||
					fmtMoney(g.sub, decimals) != fmtMoney(want.Subtotal, decimals) ||
					fmtMoney(g.tax, decimals) != fmtMoney(want.TaxAmount, decimals) ||
					fmtMoney(g.disc, decimals) != fmtMoney(want.DiscountAmount, decimals) ||
					fmtMoney(g.total, decimals) != fmtMoney(want.Total, decimals) {
					t.Errorf("item %d = %+v; want product %s unit %s qty %d subtotal %s tax %s discount %s total %s",
						i, g, want.ProductID, fmtMoney(want.UnitPrice, decimals), want.Quantity,
						fmtMoney(want.Subtotal, decimals), fmtMoney(want.TaxAmount, decimals),
						fmtMoney(want.DiscountAmount, decimals), fmtMoney(want.Total, decimals))
				}
				if itemCols["variant_id"] {
					wantVID := ""
					if want.VariantID != nil {
						wantVID = *want.VariantID
					}
					if g.variantID != wantVID {
						t.Errorf("item %d variant_id = %q, want %q", i, g.variantID, wantVID)
					}
				}
				var gotSel, wantSel any
				if g.variantSelection != "" {
					_ = json.Unmarshal([]byte(g.variantSelection), &gotSel)
				}
				if len(want.VariantSelection) > 0 && string(want.VariantSelection) != "null" {
					_ = json.Unmarshal(want.VariantSelection, &wantSel)
				}
				gj, _ := json.Marshal(gotSel)
				wj, _ := json.Marshal(wantSel)
				if string(gj) != string(wj) {
					t.Errorf("item %d variant_selection = %s, want %s", i, gj, wj)
				}
				addonHasDeducted := false
				if acols, err := store.ColumnSet(db, "order_item_addons"); err == nil && acols["inventory_deducted_quantity"] {
					addonHasDeducted = true
				}
				deductedExpr := "0"
				if addonHasDeducted {
					deductedExpr = "COALESCE(inventory_deducted_quantity, 0)"
				}
				arows, err := db.Query(`SELECT COALESCE(addon_id,''), addon_name, price, quantity, `+deductedExpr+`
					FROM order_item_addons WHERE order_item_id = ? ORDER BY id`, g.id)
				if err != nil {
					t.Fatal(err)
				}
				type gotAddon struct {
					id       string
					name     string
					price    float64
					qty      int
					deducted float64
				}
				var gotAddons []gotAddon
				for arows.Next() {
					var a gotAddon
					if err := arows.Scan(&a.id, &a.name, &a.price, &a.qty, &a.deducted); err != nil {
						t.Fatal(err)
					}
					gotAddons = append(gotAddons, a)
				}
				arows.Close()
				if len(gotAddons) != len(want.Addons) {
					t.Fatalf("item %d addons = %d, want %d", i, len(gotAddons), len(want.Addons))
				}
				for j, wa := range want.Addons {
					ga := gotAddons[j]
					wantID := ""
					if wa.AddonID != nil {
						wantID = *wa.AddonID
					}
					if ga.id != wantID || ga.name != wa.Name ||
						fmtMoney(ga.price, decimals) != fmtMoney(wa.Price, decimals) || ga.qty != wa.Quantity {
						t.Errorf("item %d addon %d = %+v, want id %s name %s price %s qty %d",
							i, j, ga, wantID, wa.Name, fmtMoney(wa.Price, decimals), wa.Quantity)
					}
					if addonHasDeducted && ga.deducted != wa.InventoryDeductedQuantity {
						t.Errorf("item %d addon %d inventory_deducted_quantity = %v, want %v",
							i, j, ga.deducted, wa.InventoryDeductedQuantity)
					}
				}
			}
			// Stock pool comparison against FloCafe's own sale (schema v161 columns).
			addonCols, _ := store.ColumnSet(db, "addons")
			if itemCols["inventory_product_id"] && itemCols["inventory_variant_id"] && addonCols["track_inventory"] {
				inv := c.Expected.Inventory
				for _, vs := range inv.VariantStocks {
					var stock float64
					if err := db.QueryRow(`SELECT stock_quantity FROM product_variants WHERE id = ?`, vs.ID).Scan(&stock); err != nil {
						t.Fatal(err)
					}
					if stock != vs.StockQuantity {
						t.Errorf("variant %s stock = %v, want %v", vs.ID, stock, vs.StockQuantity)
					}
				}
				for _, as := range inv.AddonStocks {
					var stock float64
					if err := db.QueryRow(`SELECT stock_quantity FROM addons WHERE id = ?`, as.ID).Scan(&stock); err != nil {
						t.Fatal(err)
					}
					if stock != as.StockQuantity {
						t.Errorf("addon %s stock = %v, want %v", as.ID, stock, as.StockQuantity)
					}
				}
				if len(inv.ItemInventory) != len(got) {
					t.Fatalf("inventory items = %d, want %d", len(got), len(inv.ItemInventory))
				}
				for i, want := range inv.ItemInventory {
					var deduct float64
					var invProd, invVar sql.NullString
					if err := db.QueryRow(`SELECT COALESCE(inventory_deducted_quantity,0), inventory_product_id,
						inventory_variant_id FROM order_items WHERE id = ?`, got[i].id).Scan(&deduct, &invProd, &invVar); err != nil {
						t.Fatal(err)
					}
					if deduct != want.InventoryDeductedQuantity ||
						strOrEmpty(want.InventoryProductID) != invProd.String ||
						strOrEmpty(want.InventoryVariantID) != invVar.String {
						t.Errorf("item %d inventory = deducted %v product %q variant %q; want %+v",
							i, deduct, invProd.String, invVar.String, want)
					}
					mrows, err := db.Query(`SELECT product_id, variant_id, addon_id, quantity_delta,
						movement_type, stock_after, reference_id, reason FROM inventory_movements
						WHERE reference_type = 'order_item' AND reference_id = ? ORDER BY id`, got[i].id)
					if err != nil {
						t.Fatal(err)
					}
					type gotMv struct {
						product, variant, addon, refID, reason sql.NullString
						delta, after                           float64
						kind                                   string
					}
					var mvs []gotMv
					for mrows.Next() {
						var m gotMv
						if err := mrows.Scan(&m.product, &m.variant, &m.addon, &m.delta, &m.kind,
							&m.after, &m.refID, &m.reason); err != nil {
							t.Fatal(err)
						}
						mvs = append(mvs, m)
					}
					mrows.Close()
					if len(mvs) != len(want.Movements) {
						t.Fatalf("item %d movements = %d, want %d", i, len(mvs), len(want.Movements))
					}
					for j, wm := range want.Movements {
						gm := mvs[j]
						if strOrEmpty(wm.ProductID) != gm.product.String ||
							strOrEmpty(wm.VariantID) != gm.variant.String ||
							strOrEmpty(wm.AddonID) != gm.addon.String ||
							wm.QuantityDelta != gm.delta || wm.MovementType != gm.kind ||
							wm.StockAfter != gm.after || strOrEmpty(wm.ReferenceID) != gm.refID.String ||
							strOrEmpty(wm.Reason) != gm.reason.String {
							t.Errorf("item %d movement %d = %+v; want %+v", i, j, gm, wm)
						}
					}
				}
			}
		})
	}
}

func strOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
