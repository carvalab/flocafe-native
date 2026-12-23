package stations

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"

	"app/store"
)

// Random stations, routed by FloCafe's own code: the tickets each item prints on
// and the kitchen boards that show it (scripts/golden-station-routing-from-flocafe.ts).
func TestRoutingMatchesFloCafe(t *testing.T) {
	raw, err := os.ReadFile("../testdata/golden-station-routing.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Categories [][]any
		Products   [][]any
		Cases      []struct {
			Stations []struct {
				ID                                  string
				Categories, Products, Mode, Printer *string
				Active                              int
			}
			Tickets []struct {
				Station string
				Printer *string
				Items   []string
			}
			Mine, Chef []string
			Board      map[string][]string
		}
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	db := openTestDB(t)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`PRAGMA foreign_keys = 0`)
	now := store.NowDB()
	for _, c := range golden.Categories {
		var deleted any
		if c[2] == 1.0 {
			deleted = now
		}
		exec(`INSERT INTO categories (id, name, slug, parent_id, is_active, deleted_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, ?, ?, ?)`, c[0], c[0], c[0], c[1], deleted, now, now)
	}
	categoryOf := map[string]string{}
	ids := []string{}
	for _, p := range golden.Products {
		exec(`INSERT INTO products (id, category_id, name, price, is_active, created_at, updated_at)
			VALUES (?, ?, ?, 1, 1, ?, ?)`, p[0], p[1], p[0], now, now)
		id := p[0].(string)
		ids = append(ids, id)
		categoryOf[id], _ = p[1].(string)
	}
	printers := map[string]string{"net": "pr-bar", "web": "pr-webusb"}
	for n, c := range golden.Cases {
		exec(`DELETE FROM kitchen_stations`)
		for _, s := range c.Stations {
			var printer any
			if s.Printer != nil {
				printer = printers[*s.Printer]
			}
			exec(`INSERT INTO kitchen_stations (id, name, category_ids, product_ids, routing_mode, printer_id, is_active, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, s.ID, s.ID, s.Categories, s.Products, s.Mode, printer, s.Active, now, now)
		}
		groups, err := RouteItems(db, ids)
		if err != nil {
			t.Fatal(err)
		}
		got, want := []string{}, []string{}
		for _, g := range groups {
			items := []string{}
			for _, i := range g.Indexes {
				items = append(items, ids[i])
			}
			got = append(got, fmt.Sprint(g.StationName, g.Printer != nil, items))
		}
		for _, k := range c.Tickets {
			want = append(want, fmt.Sprint(k.Station, k.Printer != nil, k.Items))
		}
		if !slices.Equal(got, want) {
			t.Fatalf("case %d tickets\n got %v\nwant %v", n, got, want)
		}
		board, err := LoadBoard(db, c.Mine, c.Chef)
		if (err != nil) != (c.Board == nil) {
			t.Fatalf("case %d board error = %v, want refused = %v", n, err, c.Board == nil)
		}
		if err != nil {
			continue
		}
		shown := map[string][]string{}
		for table := range c.Board {
			shown[table] = []string{}
			for _, id := range ids {
				if board.Shows(table, id, categoryOf[id]) {
					shown[table] = append(shown[table], id)
				}
			}
		}
		if !reflect.DeepEqual(shown, c.Board) {
			t.Fatalf("case %d board for %v chef %v\n got %v\nwant %v", n, c.Mine, c.Chef, shown, c.Board)
		}
	}
}
