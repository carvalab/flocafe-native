package stations

import (
	"database/sql"
	"strings"
	"testing"

	"app/internal/testdb"
	"app/store"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	now := store.NowDB()
	for _, c := range []struct {
		id, name string
		active   int
	}{
		{"cat-food", "Food", 1},
		{"cat-bev", "Beverages", 1},
		{"cat-dish", "Dishes", 1},
		{"cat-old", "Retired", 0},
	} {
		if _, err := db.Exec(`INSERT INTO categories (id, name, slug, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, c.id, c.name, c.id, c.active, now, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []struct {
		id, name, conn, ip string
		port               int
	}{
		{"pr-bar", "Bar Printer", "network", "192.0.2.60", 9100},
		{"pr-kitchen", "Kitchen Printer", "network", "192.0.2.61", 9100},
		{"pr-webusb", "Browser WebUSB", "webusb", "", 0},
	} {
		var ip any = p.ip
		if p.ip == "" {
			ip = nil
		}
		if _, err := db.Exec(`INSERT INTO printers (id, name, connection_type, ip_address, port, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, p.id, p.name, p.conn, ip, p.port, now, now); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestSaveStationValidation(t *testing.T) {
	openTestDB(t)
	if _, err := Save(StationInput{Name: "   "}); err == nil || !strings.Contains(err.Error(), "Name is required (1-100 characters)") {
		t.Fatalf("blank name error = %v", err)
	}
	if _, err := Save(StationInput{Name: strings.Repeat("a", 101)}); err == nil {
		t.Fatal("101-character name must fail")
	}
	if _, err := Save(StationInput{Name: "Bar", CategoryIDs: []string{"cat-missing"}}); err == nil ||
		!strings.Contains(err.Error(), "do not match an existing category") {
		t.Fatalf("missing category error = %v", err)
	}
	if _, err := Save(StationInput{Name: "Bar", CategoryIDs: []string{"cat-old"}}); err == nil {
		t.Fatal("inactive category must fail on create")
	}
	if _, err := Save(StationInput{Name: "Bar", CategoryIDs: []string{" "}}); err == nil ||
		!strings.Contains(err.Error(), "category_ids must be an array") {
		t.Fatalf("blank category error = %v", err)
	}
	if _, err := Save(StationInput{Name: "Bar", PrinterID: "pr-missing"}); err == nil ||
		!strings.Contains(err.Error(), "printer_id does not match an existing printer") {
		t.Fatalf("missing printer error = %v", err)
	}
	created, err := Save(StationInput{
		Name: "Bar", Description: " Drinks ", CategoryIDs: []string{" cat-bev ", "cat-bev"},
		PrinterID: "pr-bar", SortOrder: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "Bar" || created.Description != "Drinks" || !created.IsActive ||
		len(created.CategoryIDs) != 1 || created.CategoryIDs[0] != "cat-bev" ||
		created.PrinterID != "pr-bar" || created.SortOrder != 2 || created.ID == "" {
		t.Fatalf("created = %+v", created)
	}
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("list = %+v", list)
	}
}

// FloCafe v164: a category or a menu item can print at several stations, and
// only one active station takes everything else (main/routes/kitchen-stations.ts).
func TestSaveStationRouting(t *testing.T) {
	db := openTestDB(t)
	now := store.NowDB()
	if _, err := db.Exec(`INSERT INTO products (id, category_id, name, price, is_active, created_at, updated_at)
		VALUES ('prod-cola', 'cat-bev', 'Cola', 40, 1, ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	save := func(in StationInput) Station {
		t.Helper()
		s, err := Save(in)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	refused := func(in StationInput, want string) {
		t.Helper()
		if _, err := Save(in); err == nil || err.Error() != want {
			t.Fatalf("Save error = %v, want %q", err, want)
		}
	}
	a := save(StationInput{Name: "A", CategoryIDs: []string{"cat-food", "cat-bev"}})
	b := save(StationInput{Name: "B", RoutingMode: ModeSelected, CategoryIDs: []string{"cat-bev"}, ProductIDs: []string{"prod-cola"}})
	if a, _ = Get(a.ID); len(a.CategoryIDs) != 2 || a.RoutingMode != ModeSelected || b.ProductIDs[0] != "prod-cola" {
		t.Fatalf("a = %+v, b = %+v: both keep Beverages", a, b)
	}
	refused(StationInput{Name: "C", RoutingMode: ModeSelected}, "Choose at least one category or menu item for this station.")
	refused(StationInput{Name: "C", RoutingMode: "some"}, "routing_mode must be one of all, selected or rest")
	refused(StationInput{Name: "C", ProductIDs: []string{"prod-none"}}, "One or more product_ids do not match an existing menu item")
	expo := save(StationInput{Name: "Expo"})
	save(StationInput{ID: expo.ID, Name: "Expo 2"})
	refused(StationInput{Name: "C"}, `Only one active station can print everything else, and "Expo 2" already does.`)
	refused(StationInput{ID: b.ID, Name: "B", RoutingMode: ModeRest}, `Only one active station can print everything else, and "Expo 2" already does.`)
	if b = save(StationInput{ID: b.ID, Name: "B", RoutingMode: ModeAll, CategoryIDs: []string{"cat-bev"}}); len(b.CategoryIDs)+len(b.ProductIDs) != 0 {
		t.Fatalf("an every item station keeps no picks: %+v", b)
	}
}

func TestUpdateRetainsHistoricalCategory(t *testing.T) {
	db := openTestDB(t)
	created, err := Save(StationInput{Name: "Kitchen", CategoryIDs: []string{"cat-old"}, PrinterID: "pr-kitchen"})
	// cat-old is inactive, so create refuses; make a valid station first.
	if err == nil {
		t.Fatalf("create with inactive category should fail, got %+v", created)
	}
	created, err = Save(StationInput{Name: "Kitchen", CategoryIDs: []string{"cat-food"}, PrinterID: "pr-kitchen"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE categories SET is_active = 0 WHERE id = 'cat-old'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE kitchen_stations SET category_ids = '["cat-food","cat-old"]' WHERE id = ?`, created.ID); err != nil {
		t.Fatal(err)
	}
	updated, err := Save(StationInput{ID: created.ID, Name: "Kitchen", CategoryIDs: []string{"cat-food", "cat-old", "cat-dish"}, PrinterID: "pr-kitchen"})
	if err != nil {
		t.Fatalf("update keeping inactive category: %v", err)
	}
	joined := strings.Join(updated.CategoryIDs, ",")
	if joined != "cat-food,cat-old,cat-dish" {
		t.Fatalf("categories = %s", joined)
	}
	if _, err := Save(StationInput{ID: created.ID, Name: "Kitchen", CategoryIDs: []string{"cat-food", "cat-old", "cat-missing"}, PrinterID: "pr-kitchen"}); err == nil {
		t.Fatal("new unknown category must fail on update")
	}
}

func TestDeleteArchivesAndChecksTables(t *testing.T) {
	db := openTestDB(t)
	created, err := Save(StationInput{Name: "Bar", CategoryIDs: []string{"cat-bev"}, PrinterID: "pr-bar"})
	if err != nil {
		t.Fatal(err)
	}
	now := store.NowDB()
	if _, err := db.Exec(`INSERT INTO tables (id, number, kitchen_station_id, created_at, updated_at) VALUES ('tbl-x', '99', ?, ?, ?)`,
		created.ID, now, now); err != nil {
		t.Fatal(err)
	}
	if err := Delete(created.ID); err == nil || !strings.Contains(err.Error(), "Cannot delete station with assigned tables") {
		t.Fatalf("delete with table = %v", err)
	}
	if _, err := db.Exec(`UPDATE tables SET kitchen_station_id = NULL WHERE id = 'tbl-x'`); err != nil {
		t.Fatal(err)
	}
	if err := Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("archived station still listed: %+v", list)
	}
	got, err := Get(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.IsActive {
		t.Fatal("deleted station must stay archived, not removed")
	}
	if err := Delete("no-such-station"); err != ErrNotFound {
		t.Fatalf("delete missing = %v", err)
	}
}

func TestRouteItemsSplitsByCategoryAndParent(t *testing.T) {
	db := openTestDB(t)
	now := store.NowDB()
	for _, c := range []string{"cat-sub", "cat-unmapped"} {
		parent := any(nil)
		if c == "cat-sub" {
			parent = "cat-food"
		}
		if _, err := db.Exec(`INSERT INTO categories (id, name, slug, parent_id, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, ?, ?)`, c, c, c, parent, now, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []struct{ id, cat string }{
		{"prod-food", "cat-food"},
		{"prod-bev", "cat-bev"},
		{"prod-sub", "cat-sub"},
		{"prod-other", "cat-unmapped"},
	} {
		if _, err := db.Exec(`INSERT INTO products (id, category_id, name, price, is_active, created_at, updated_at)
			VALUES (?, ?, ?, 100, 1, ?, ?)`, p.id, p.cat, p.id, now, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Save(StationInput{Name: "Bar", CategoryIDs: []string{"cat-bev"}, PrinterID: "pr-bar"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(StationInput{Name: "Grill", CategoryIDs: []string{"cat-food"}, PrinterID: "pr-kitchen"}); err != nil {
		t.Fatal(err)
	}
	groups, err := RouteItems(db, []string{"prod-food", "prod-bev", "prod-sub", "prod-other"})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 3 {
		t.Fatalf("groups = %+v", groups)
	}
	if groups[0].StationName != "Grill" || groups[0].Printer == nil || groups[0].Printer.Target != "tcp://192.0.2.61:9100" ||
		len(groups[0].Indexes) != 2 || groups[0].Indexes[0] != 0 || groups[0].Indexes[1] != 2 {
		t.Fatalf("group 0 = %+v", groups[0])
	}
	if groups[1].StationName != "Bar" || groups[1].Printer == nil || len(groups[1].Indexes) != 1 || groups[1].Indexes[0] != 1 {
		t.Fatalf("group 1 = %+v", groups[1])
	}
	if groups[2].StationName != "Kitchen" || groups[2].Printer != nil || len(groups[2].Indexes) != 1 || groups[2].Indexes[0] != 3 {
		t.Fatalf("fallback group = %+v", groups[2])
	}
}

func TestRouteItemsSkipsMisconfiguredStationsAndFallsBack(t *testing.T) {
	db := openTestDB(t)
	now := store.NowDB()
	if _, err := db.Exec(`INSERT INTO products (id, category_id, name, price, is_active, created_at, updated_at)
		VALUES ('prod-bev', 'cat-bev', 'Cola', 40, 1, ?, ?)`, now, now); err != nil {
		t.Fatal(err)
	}
	groups, err := RouteItems(db, []string{"prod-bev"})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].StationName != "Kitchen" || groups[0].Printer != nil || len(groups[0].Indexes) != 1 {
		t.Fatalf("no stations groups = %+v", groups)
	}
	// WebUSB printer, station without printer, inactive station and malformed JSON are all skipped.
	db.Exec(`INSERT INTO kitchen_stations (id, name, category_ids, printer_id, is_active, created_at, updated_at)
		VALUES ('s-webusb', 'Web', '["cat-bev"]', 'pr-webusb', 1, ?, ?)`, now, now)
	db.Exec(`INSERT INTO kitchen_stations (id, name, category_ids, printer_id, is_active, created_at, updated_at)
		VALUES ('s-noprint', 'NoPrint', '["cat-bev"]', NULL, 1, ?, ?)`, now, now)
	db.Exec(`INSERT INTO kitchen_stations (id, name, category_ids, printer_id, is_active, created_at, updated_at)
		VALUES ('s-off', 'Off', '["cat-bev"]', 'pr-bar', 0, ?, ?)`, now, now)
	db.Exec(`INSERT INTO kitchen_stations (id, name, category_ids, printer_id, is_active, created_at, updated_at)
		VALUES ('s-badjson', 'Bad', '{oops', 'pr-bar', 1, ?, ?)`, now, now)
	groups, err = RouteItems(db, []string{"prod-bev"})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].StationName != "Kitchen" || groups[0].Printer != nil {
		t.Fatalf("misconfigured station groups = %+v", groups)
	}
	// A station with no categories catches everything else.
	if _, err := Save(StationInput{Name: "Expo", PrinterID: "pr-bar"}); err != nil {
		t.Fatal(err)
	}
	groups, err = RouteItems(db, []string{"prod-bev"})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].StationName != "Expo" || groups[0].Printer == nil {
		t.Fatalf("unrestricted station groups = %+v", groups)
	}
}

// FloCafe's KDS reads the active stations under kitchen.use (main/routes/kds.ts:84,309);
// only station edits need kitchen.stations.manage (main/routes/kitchen-stations.ts:87).
func TestChefCanListStationsButNotManageThem(t *testing.T) {
	db := openTestDB(t)
	now := store.NowDB()
	for _, u := range []struct{ id, name, role string }{
		{"u-chef-test", "Test Chef", "chef"},
		{"u-cashier-test", "Test Cashier", "cashier"},
	} {
		if _, err := db.Exec(`INSERT INTO users (id, name, email, password, role, is_active, created_at, updated_at)
			VALUES (?, ?, ?, 'x', ?, 1, ?, ?)`, u.id, u.name, u.id+"@test.local", u.role, now, now); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Save(StationInput{Name: "Grill"}); err != nil {
		t.Fatal(err)
	}
	list, err := ListAs("u-chef-test")
	if err != nil {
		t.Fatalf("chef listStations: %v", err)
	}
	if len(list) != 1 || list[0].Name != "Grill" {
		t.Fatalf("chef stations = %+v", list)
	}
	if _, err := SaveAs("u-chef-test", StationInput{Name: "Bar"}); err == nil {
		t.Fatal("chef must not save stations")
	}
	if _, err := ListAs("u-cashier-test"); err == nil {
		t.Fatal("cashier must not list stations")
	}
}
