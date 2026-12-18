package pos

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"app/internal/testdb"
	"app/receipt"
	"app/stations"
	"app/store"
)

type splitScenario struct {
	ID         string             `json:"id"`
	Order      receipt.KotOrder   `json:"order"`
	Options    receipt.KotOptions `json:"options"`
	Categories []struct {
		ID       string  `json:"id"`
		Name     string  `json:"name"`
		ParentID *string `json:"parent_id"`
	} `json:"categories"`
	Products []struct {
		ID         string `json:"id"`
		CategoryID string `json:"category_id"`
		Name       string `json:"name"`
	} `json:"products"`
	Printers []struct {
		ID         string  `json:"id"`
		Name       string  `json:"name"`
		Connection string  `json:"connection_type"`
		IP         *string `json:"ip_address"`
		Port       int     `json:"port"`
	} `json:"printers"`
	Stations []struct {
		ID          string   `json:"id"`
		Name        string   `json:"name"`
		CategoryIDs []string `json:"category_ids"`
		PrinterID   *string  `json:"printer_id"`
		IsActive    int      `json:"is_active"`
		SortOrder   int      `json:"sort_order"`
	} `json:"stations"`
	Items []struct {
		ProductID           string             `json:"product_id"`
		ProductName         string             `json:"product_name"`
		Quantity            float64            `json:"quantity"`
		Status              string             `json:"status"`
		RequiresKitchen     *int               `json:"requires_kitchen"`
		SpecialInstructions string             `json:"special_instructions"`
		VariantSelection    json.RawMessage    `json:"variant_selection"`
		Addons              []receipt.KotAddon `json:"addons"`
	} `json:"items"`
}

type splitGolden struct {
	Groups []struct {
		StationName   string   `json:"stationName"`
		PrinterID     *string  `json:"printerId"`
		PrinterTarget *string  `json:"printerTarget"`
		ProductIDs    []string `json:"productIds"`
	} `json:"groups"`
	Tickets []struct {
		Lines       []string `json:"lines"`
		BytesBase64 string   `json:"bytesBase64"`
	} `json:"tickets"`
}

func seedSplitScenario(t *testing.T, db *sql.DB, sc splitScenario) {
	t.Helper()
	now := store.NowDB()
	for _, c := range sc.Categories {
		var parent any
		if c.ParentID != nil {
			parent = *c.ParentID
		}
		if _, err := db.Exec(`INSERT INTO categories (id, name, slug, parent_id, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, ?, ?)`, c.ID, c.Name, c.ID, parent, now, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range sc.Products {
		if _, err := db.Exec(`INSERT INTO products (id, category_id, name, price, is_active, created_at, updated_at)
			VALUES (?, ?, ?, 100, 1, ?, ?)`, p.ID, p.CategoryID, p.Name, now, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range sc.Printers {
		var ip any
		if p.IP != nil {
			ip = *p.IP
		}
		if _, err := db.Exec(`INSERT INTO printers (id, name, connection_type, ip_address, port, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, p.ID, p.Name, p.Connection, ip, p.Port, now, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range sc.Stations {
		categoryJSON, _ := json.Marshal(s.CategoryIDs)
		var printer any
		if s.PrinterID != nil {
			printer = *s.PrinterID
		}
		if _, err := db.Exec(`INSERT INTO kitchen_stations
			(id, name, category_ids, printer_id, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			s.ID, s.Name, string(categoryJSON), printer, s.IsActive, s.SortOrder, now, now); err != nil {
			t.Fatal(err)
		}
	}
}

func TestKOTStationSplitGoldensMatchFloCafe(t *testing.T) {
	fixtureRaw, err := os.ReadFile(filepath.Join("..", "testdata", "kot-fixture.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Routing []splitScenario `json:"routing"`
	}
	if err := json.Unmarshal(fixtureRaw, &fixture); err != nil {
		t.Fatal(err)
	}
	goldenRaw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-kot.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Routing map[string]splitGolden `json:"routing"`
	}
	if err := json.Unmarshal(goldenRaw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Routing) < 4 {
		t.Fatalf("want at least 4 routing scenarios, got %d", len(fixture.Routing))
	}
	for _, sc := range fixture.Routing {
		t.Run(sc.ID, func(t *testing.T) {
			want, ok := golden.Routing[sc.ID]
			if !ok {
				t.Fatalf("no golden routing for %s", sc.ID)
			}
			testdb.Copy(t)
			db, err := store.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			seedSplitScenario(t, db, sc)

			productIDs := make([]string, len(sc.Items))
			for i, it := range sc.Items {
				productIDs[i] = it.ProductID
			}
			groups, err := stations.RouteItems(db, productIDs)
			if err != nil {
				t.Fatal(err)
			}
			if len(groups) != len(want.Groups) {
				t.Fatalf("groups = %+v, want %d groups", groups, len(want.Groups))
			}
			for i, group := range groups {
				expected := want.Groups[i]
				if group.StationName != expected.StationName {
					t.Errorf("group %d station = %q, want %q", i, group.StationName, expected.StationName)
				}
				if expected.PrinterTarget == nil {
					if group.Printer != nil && group.Printer.Target != "" {
						t.Errorf("group %d printer = %+v, want no station printer", i, group.Printer)
					}
				} else if group.Printer == nil || group.Printer.Target != *expected.PrinterTarget {
					t.Errorf("group %d printer = %+v, want target %s", i, group.Printer, *expected.PrinterTarget)
				}
				gotProducts := make([]string, 0, len(group.Indexes))
				for _, idx := range group.Indexes {
					gotProducts = append(gotProducts, sc.Items[idx].ProductID)
				}
				if len(gotProducts) != len(expected.ProductIDs) {
					t.Fatalf("group %d items = %v, want %v", i, gotProducts, expected.ProductIDs)
				}
				for j := range gotProducts {
					if gotProducts[j] != expected.ProductIDs[j] {
						t.Errorf("group %d item %d = %s, want %s", i, j, gotProducts[j], expected.ProductIDs[j])
					}
				}

				var items []receipt.KotItem
				for _, idx := range group.Indexes {
					it := sc.Items[idx]
					items = append(items, receipt.KotItem{
						ProductName: it.ProductName, Quantity: it.Quantity, Status: it.Status,
						RequiresKitchen: it.RequiresKitchen, SpecialInstructions: it.SpecialInstructions,
						VariantSelection: it.VariantSelection, Addons: it.Addons,
					})
				}
				lines, data := receipt.BuildKOT(sc.Order, items, group.StationName, sc.Options)
				ticket := want.Tickets[i]
				if len(lines) != len(ticket.Lines) {
					t.Fatalf("group %d lines = %d, want %d\ngot:\n%v\nwant:\n%v", i, len(lines), len(ticket.Lines), lines, ticket.Lines)
				}
				for j := range lines {
					if lines[j] != ticket.Lines[j] {
						t.Errorf("group %d line %d = %q, want %q", i, j, lines[j], ticket.Lines[j])
					}
				}
				wantBytes, err := base64.StdEncoding.DecodeString(ticket.BytesBase64)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(data, wantBytes) {
					t.Fatalf("group %d bytes differ (got %d, want %d)", i, len(data), len(wantBytes))
				}
			}
		})
	}
}
