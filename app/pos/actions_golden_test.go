package pos

import (
	"app/internal/testdb"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"app/money"
	"app/settings"
	"app/store"
)

type actionsGoldenFile struct {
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
		Items     []struct {
			ProductID     string  `json:"productId"`
			Name          string  `json:"name"`
			UnitPrice     float64 `json:"unitPrice"`
			Quantity      int     `json:"quantity"`
			TaxCategoryID string  `json:"taxCategoryId"`
			TaxBehavior   string  `json:"taxBehavior"`
		} `json:"items"`
		Ops []struct {
			Kind          string  `json:"kind"`
			ItemIndex     int     `json:"itemIndex"`
			Type          string  `json:"type"`
			Value         float64 `json:"value"`
			Reason        string  `json:"reason"`
			PrepareStatus string  `json:"prepareStatus"`
		} `json:"ops"`
		Expected struct {
			Order struct {
				Subtotal       float64 `json:"subtotal"`
				TaxAmount      float64 `json:"taxAmount"`
				DiscountAmount float64 `json:"discountAmount"`
				DiscountType   string  `json:"discountType"`
				DiscountValue  float64 `json:"discountValue"`
				Total          float64 `json:"total"`
				RoundOff       float64 `json:"roundOff"`
				Status         string  `json:"status"`
				DiscountReason string  `json:"discountReason"`
			} `json:"order"`
			Bill struct {
				Subtotal       float64 `json:"subtotal"`
				TaxAmount      float64 `json:"taxAmount"`
				DiscountAmount float64 `json:"discountAmount"`
				DiscountType   string  `json:"discountType"`
				DiscountValue  float64 `json:"discountValue"`
				Total          float64 `json:"total"`
				Balance        float64 `json:"balance"`
				RoundOff       float64 `json:"roundOff"`
			} `json:"bill"`
			Items []struct {
				Status         string  `json:"status"`
				Quantity       int     `json:"quantity"`
				UnitPrice      float64 `json:"unitPrice"`
				Subtotal       float64 `json:"subtotal"`
				TaxAmount      float64 `json:"taxAmount"`
				DiscountAmount float64 `json:"discountAmount"`
				Total          float64 `json:"total"`
			} `json:"items"`
		} `json:"expected"`
	} `json:"cases"`
}

func copyGoldenDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func installPackForTest(t *testing.T, db *sql.DB, dbFile, packName, country string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "packs", packName+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM country_packs`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM country_pack_versions`); err != nil {
		t.Fatal(err)
	}
	versionID := "test-" + packName + "@1.0.0"
	if _, err := db.Exec(`INSERT INTO country_pack_versions
		(id, pack_id, version, schema_version, manifest_json, pack_json, digest, signature, effective_from, min_flo_version, published_at, status, created_at)
		VALUES (?, ?, '1.0.0', 1, '{}', ?, '', NULL, '2026-01-01', '2.4.0', '2026-01-01', 'active', datetime('now'))`,
		versionID, "test-"+packName, string(raw)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO country_packs (id, publisher, country, jurisdiction, active_version_id, status, created_at, updated_at)
		VALUES (?, 'test', ?, '*', ?, 'active', datetime('now'), datetime('now'))`,
		"test-"+packName, country, versionID); err != nil {
		t.Fatal(err)
	}
}

func fmtMoney(v float64, decimals int) string {
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

func TestGoldenOrderActionsMatchFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-actions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var gf actionsGoldenFile
	if err := json.Unmarshal(raw, &gf); err != nil {
		t.Fatal(err)
	}
	if len(gf.Cases) < 6 {
		t.Fatalf("golden has %d cases, want 6+", len(gf.Cases))
	}
	dbFile := copyGoldenDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	owner, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	// Create an active owner actor and a manager with PIN 1234 for voids.
	if _, err := db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active, created_at, updated_at)
		VALUES ('golden-owner', 'Golden Owner', 'go@test.local', 'x', 'owner', NULL, 1, datetime('now'), datetime('now'))`); err != nil {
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
			set("discount_requires_approval", "false")
			set("discount_max_percentage", "0")
			set("discount_max_amount", "0")
			set("split_checks_enabled", "true")
			installPackForTest(t, db, dbFile, c.Pack, c.Tenant.Country)
			for _, it := range c.Items {
				if _, err := db.Exec(`DELETE FROM products WHERE id = ?`, it.ProductID); err != nil {
					t.Fatal(err)
				}
				if _, err := db.Exec(`INSERT INTO products (id, category_id, name, price, is_active, tax_category_id, tax_behavior, tax_type, created_at, updated_at)
					VALUES (?, 'cat-demo-main', ?, ?, 1, ?, ?, 'exclusive', datetime('now'), datetime('now'))`,
					it.ProductID, it.Name, it.UnitPrice, it.TaxCategoryID, it.TaxBehavior); err != nil {
					t.Fatal(err)
				}
			}
			qc, err := loadQuoteContext()
			if err != nil {
				t.Fatal(err)
			}
			var qItems []QuoteItem
			for _, it := range c.Items {
				qItems = append(qItems, QuoteItem{ProductID: it.ProductID, Quantity: it.Quantity})
			}
			res, err := computeQuote(qc, QuoteInput{Items: qItems, OrderType: c.OrderType})
			if err != nil {
				t.Fatal(err)
			}
			createInput, err := inputToCreate(qc, QuoteInput{Items: qItems, OrderType: c.OrderType}, c.OrderType, "", res, "")
			if err != nil {
				t.Fatal(err)
			}
			created, err := CreateOrder(createInput)
			if err != nil {
				t.Fatal(err)
			}
			for _, op := range c.Ops {
				switch op.Kind {
				case "orderDiscount":
					if _, err := ApplyOrderDiscount("golden-owner", created.OrderID, op.Type, op.Value, op.Reason, "", "", false); err != nil {
						t.Fatalf("order discount: %v", err)
					}
				case "itemDiscount":
					itemID := itemIDAt(t, db, created.OrderID, op.ItemIndex)
					if _, err := ApplyItemDiscount("golden-owner", created.OrderID, itemID, op.Type, op.Value, "", ""); err != nil {
						t.Fatalf("item discount: %v", err)
					}
				case "cancelItem":
					itemID := itemIDAt(t, db, created.OrderID, op.ItemIndex)
					if op.PrepareStatus != "pending" {
						if _, err := db.Exec(`UPDATE order_items SET status = ? WHERE id = ?`, op.PrepareStatus, itemID); err != nil {
							t.Fatal(err)
						}
					}
					approver, pin := "", ""
					if op.PrepareStatus != "pending" {
						approver, pin = goldenManager(t, db), "1234"
					}
					if _, err := RemoveOrderItem("golden-owner", created.OrderID, itemID, "golden", approver, pin); err != nil {
						t.Fatalf("cancel/void: %v", err)
					}
				}
			}
			var order a
			_ = order
			checkOrderActionGolden(t, db, created.OrderID, created.BillID, c)
		})
	}
}

type a struct{}

func itemIDAt(t *testing.T, db *sql.DB, orderID int64, index int) int64 {
	t.Helper()
	rows, err := db.Query(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if index < 0 || index >= len(ids) {
		t.Fatalf("item index %d out of range (%d items)", index, len(ids))
	}
	return ids[index]
}

func goldenManager(t *testing.T, db *sql.DB) string {
	t.Helper()
	_, err := db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active, created_at, updated_at)
		VALUES ('golden-manager', 'Golden Manager', 'gm@test.local', 'x', 'manager',
		'$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC', 1, datetime('now'), datetime('now'))`)
	if err != nil {
		t.Fatal(err)
	}
	return "golden-manager"
}

func checkOrderActionGolden(t *testing.T, db *sql.DB, orderID, billID int64, c struct {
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
	Items     []struct {
		ProductID     string  `json:"productId"`
		Name          string  `json:"name"`
		UnitPrice     float64 `json:"unitPrice"`
		Quantity      int     `json:"quantity"`
		TaxCategoryID string  `json:"taxCategoryId"`
		TaxBehavior   string  `json:"taxBehavior"`
	} `json:"items"`
	Ops []struct {
		Kind          string  `json:"kind"`
		ItemIndex     int     `json:"itemIndex"`
		Type          string  `json:"type"`
		Value         float64 `json:"value"`
		Reason        string  `json:"reason"`
		PrepareStatus string  `json:"prepareStatus"`
	} `json:"ops"`
	Expected struct {
		Order struct {
			Subtotal       float64 `json:"subtotal"`
			TaxAmount      float64 `json:"taxAmount"`
			DiscountAmount float64 `json:"discountAmount"`
			DiscountType   string  `json:"discountType"`
			DiscountValue  float64 `json:"discountValue"`
			Total          float64 `json:"total"`
			RoundOff       float64 `json:"roundOff"`
			Status         string  `json:"status"`
			DiscountReason string  `json:"discountReason"`
		} `json:"order"`
		Bill struct {
			Subtotal       float64 `json:"subtotal"`
			TaxAmount      float64 `json:"taxAmount"`
			DiscountAmount float64 `json:"discountAmount"`
			DiscountType   string  `json:"discountType"`
			DiscountValue  float64 `json:"discountValue"`
			Total          float64 `json:"total"`
			Balance        float64 `json:"balance"`
			RoundOff       float64 `json:"roundOff"`
		} `json:"bill"`
		Items []struct {
			Status         string  `json:"status"`
			Quantity       int     `json:"quantity"`
			UnitPrice      float64 `json:"unitPrice"`
			Subtotal       float64 `json:"subtotal"`
			TaxAmount      float64 `json:"taxAmount"`
			DiscountAmount float64 `json:"discountAmount"`
			Total          float64 `json:"total"`
		} `json:"items"`
	} `json:"expected"`
}) {
	t.Helper()
	decimals := 2
	if c.Tenant.Currency == "JPY" {
		decimals = 0
	}
	var os1, ot, oda, odv, ototal, oro float64
	var ost, odt, odr string
	if err := db.QueryRow(`SELECT COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0),
		COALESCE(discount_type,''), COALESCE(discount_value,0), COALESCE(total,0), COALESCE(round_off,0), COALESCE(status,''), COALESCE(discount_reason,'')
		FROM orders WHERE id = ?`, orderID).Scan(&os1, &ot, &oda, &odt, &odv, &ototal, &oro, &ost, &odr); err != nil {
		t.Fatal(err)
	}
	w := c.Expected.Order
	if fmtMoney(os1, decimals) != fmtMoney(w.Subtotal, decimals) {
		t.Errorf("order subtotal = %s, want %s", fmtMoney(os1, decimals), fmtMoney(w.Subtotal, decimals))
	}
	if fmtMoney(ot, decimals) != fmtMoney(w.TaxAmount, decimals) {
		t.Errorf("order tax = %s, want %s", fmtMoney(ot, decimals), fmtMoney(w.TaxAmount, decimals))
	}
	if fmtMoney(oda, decimals) != fmtMoney(w.DiscountAmount, decimals) {
		t.Errorf("order discount = %s, want %s", fmtMoney(oda, decimals), fmtMoney(w.DiscountAmount, decimals))
	}
	if fmtMoney(ototal, decimals) != fmtMoney(w.Total, decimals) {
		t.Errorf("order total = %s, want %s", fmtMoney(ototal, decimals), fmtMoney(w.Total, decimals))
	}
	if odt != w.DiscountType || fmtMoney(odv, decimals) != fmtMoney(w.DiscountValue, decimals) {
		t.Errorf("order discount type/value = %q/%s, want %q/%s", odt, fmtMoney(odv, decimals), w.DiscountType, fmtMoney(w.DiscountValue, decimals))
	}
	if ost != w.Status {
		t.Errorf("order status = %q, want %q", ost, w.Status)
	}
	if odr != w.DiscountReason {
		t.Errorf("order discount reason = %q, want %q", odr, w.DiscountReason)
	}
	var bs, bt, bda, bdv, btotal, bbal, bro float64
	var bdt string
	if err := db.QueryRow(`SELECT COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0),
		COALESCE(discount_type,''), COALESCE(discount_value,0), COALESCE(total,0), COALESCE(balance,0), COALESCE(round_off,0)
		FROM bills WHERE id = ?`, billID).Scan(&bs, &bt, &bda, &bdt, &bdv, &btotal, &bbal, &bro); err != nil {
		t.Fatal(err)
	}
	wb := c.Expected.Bill
	if fmtMoney(bs, decimals) != fmtMoney(wb.Subtotal, decimals) || fmtMoney(bt, decimals) != fmtMoney(wb.TaxAmount, decimals) ||
		fmtMoney(bda, decimals) != fmtMoney(wb.DiscountAmount, decimals) || fmtMoney(btotal, decimals) != fmtMoney(wb.Total, decimals) ||
		fmtMoney(bbal, decimals) != fmtMoney(wb.Balance, decimals) || fmtMoney(bro, decimals) != fmtMoney(wb.RoundOff, decimals) {
		t.Errorf("bill = subtotal %s tax %s discount %s total %s balance %s roundoff %s; want %+v",
			fmtMoney(bs, decimals), fmtMoney(bt, decimals), fmtMoney(bda, decimals), fmtMoney(btotal, decimals), fmtMoney(bbal, decimals), fmtMoney(bro, decimals), wb)
	}
	if bdt != wb.DiscountType || fmtMoney(bdv, decimals) != fmtMoney(wb.DiscountValue, decimals) {
		t.Errorf("bill discount type/value = %q/%s, want %q/%s", bdt, fmtMoney(bdv, decimals), wb.DiscountType, fmtMoney(wb.DiscountValue, decimals))
	}
	rows, err := db.Query(`SELECT COALESCE(status,''), COALESCE(quantity,0), COALESCE(unit_price,0), COALESCE(subtotal,0),
		COALESCE(tax_amount,0), COALESCE(discount_amount,0), COALESCE(total,0) FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []struct {
		st                  string
		qty                 int
		up                  float64
		sub, tax, disc, tot float64
	}
	for rows.Next() {
		var x struct {
			st                  string
			qty                 int
			up                  float64
			sub, tax, disc, tot float64
		}
		if err := rows.Scan(&x.st, &x.qty, &x.up, &x.sub, &x.tax, &x.disc, &x.tot); err != nil {
			t.Fatal(err)
		}
		got = append(got, x)
	}
	if len(got) != len(c.Expected.Items) {
		t.Fatalf("items count = %d, want %d", len(got), len(c.Expected.Items))
	}
	for i, want := range c.Expected.Items {
		g := got[i]
		if g.st != want.Status || g.qty != want.Quantity ||
			fmtMoney(g.up, decimals) != fmtMoney(want.UnitPrice, decimals) ||
			fmtMoney(g.sub, decimals) != fmtMoney(want.Subtotal, decimals) ||
			fmtMoney(g.tax, decimals) != fmtMoney(want.TaxAmount, decimals) ||
			fmtMoney(g.disc, decimals) != fmtMoney(want.DiscountAmount, decimals) ||
			fmtMoney(g.tot, decimals) != fmtMoney(want.Total, decimals) {
			t.Errorf("item %d = %+v; want status %s qty %d unit %s subtotal %s tax %s discount %s total %s",
				i, g, want.Status, want.Quantity, fmtMoney(want.UnitPrice, decimals), fmtMoney(want.Subtotal, decimals),
				fmtMoney(want.TaxAmount, decimals), fmtMoney(want.DiscountAmount, decimals), fmtMoney(want.Total, decimals))
		}
	}
}

var (
	_ = settings.Settings{}
	_ = store.DBPath
	_ = money.Input{}
)
