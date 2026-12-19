// Gallery seed implementation for the A2 matrix and layout probe
// (docs/spec/ux-polish.md). It runs only in tests; gallery_seed.go registers
// the hooks and types for the TSX module "app/gallerytest".
package main

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
	"github.com/nsgo-dev/nsgo/core"

	"app/hub"
)

func init() {
	galleryHooks.Seed = seedGallery
	galleryHooks.Kitchen = galleryKitchenTickets
	galleryHooks.SetFontScale = setGalleryFontScale
	// The gallery shows a fixed Wi-Fi plus Ethernet address pair on every host.
	hub.LocalIPv4s = func() []string { return []string{"192.168.1.20", "10.0.0.5"} }
}

func setGalleryFontScale(cx *core.Scope, scale float64) {
	if scale > 0 {
		cx.SetFontScale(float32(scale))
	}
}

const galleryOwner = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

var galleryBasePath string

func galleryDBPath() string {
	if p := os.Getenv("FLO_DB"); p != "" {
		return p
	}
	return filepath.Join("testdata", "flo.db")
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// seedGallery points FLO_DB at a fresh gallery copy for state: "base" is a plain
// copy, "shared" points back at the DB the other tests use, "dense" seeds the A2 dense data, "empty"
// removes products and orders, and "error" points FLO_DB at a missing file so
// the screens show their own error banner. Every seed writes a new file and
// never touches the shared test DB: on Windows the copy over an open DB failed
// silently and left the later TSX tests with no tables (run 50391799241), and a
// gallery app that still held the shared DB made the Windows restore test fail
// with "being used by another process" (run 50397377122).
func seedGallery(state string) error {
	if galleryBasePath == "" {
		galleryBasePath = galleryDBPath()
		dir, err := os.MkdirTemp("", "flo-gallery-")
		if err != nil {
			return err
		}
		galleryDir = dir
		galleryPristine = filepath.Join(dir, "pristine.db")
		// VACUUM INTO also takes the rows still in the WAL of the shared DB.
		src, err := sql.Open("sqlite3", "file:"+galleryBasePath+"?_pragma=busy_timeout(5000)")
		if err != nil {
			return err
		}
		_, err = src.Exec("VACUUM INTO ?", galleryPristine)
		src.Close()
		if err != nil {
			return err
		}
	}
	if state == "shared" {
		return os.Setenv("FLO_DB", galleryBasePath)
	}
	if state == "error" {
		return os.Setenv("FLO_DB", filepath.Join(galleryDir, "gallery-missing.db"))
	}
	gallerySeq++
	path := filepath.Join(galleryDir, fmt.Sprintf("gallery-%d.db", gallerySeq))
	if err := copyFile(galleryPristine, path); err != nil {
		return err
	}
	if state == "base" || state == "" {
		return os.Setenv("FLO_DB", path)
	}
	if err := seedGalleryFile(path, state); err != nil {
		return err
	}
	return os.Setenv("FLO_DB", path)
}

var (
	galleryDir, galleryPristine string
	gallerySeq                  int
)

func seedGalleryFile(path, state string) error {
	db, err := sql.Open("sqlite3", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec("PRAGMA foreign_keys = OFF"); err != nil {
		return err
	}
	if err := clearGalleryData(db); err != nil {
		return err
	}
	if state == "empty" {
		return nil
	}
	if state != "dense" {
		return fmt.Errorf("gallery seed: unknown state %q", state)
	}
	return seedGalleryDense(db)
}

func clearGalleryData(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range []string{
		"order_item_addons", "refunds", "bills", "order_items", "orders", "held_orders",
		"product_variants", "addon_group_product", "addons", "addon_groups", "category_addon_groups",
		"recipes", "recipe_items", "products", "categories", "tables",
		"cash_drawer_movements", "cash_sessions", "cash_closures", "manual_payment_methods",
	} {
		if _, err := tx.Exec("DELETE FROM " + t); err != nil {
			return fmt.Errorf("clear %s: %w", t, err)
		}
	}
	_, _ = tx.Exec(`DELETE FROM sqlite_sequence WHERE name IN ('orders','order_items','bills','cash_sessions')`)
	return tx.Commit()
}

func seedGalleryDense(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	nowStr := now.Format("2006-01-02 15:04:05")

	catNames := []string{
		"Starters", "Main Course", "Beverages", "Desserts", "Breads", "Rice and Biryani",
		"Tandoor and Grills", "South Indian Breakfast", "Chinese and Indo-Chinese",
		"Family Combos and Party Platters", "Healthy Salads and Soups", "Chef Specials of the Season",
	}
	for i, name := range catNames {
		if _, err := tx.Exec(`INSERT INTO categories (id, name, slug, sort_order, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, ?, ?)`, fmt.Sprintf("cat-%02d", i+1), name, fmt.Sprintf("cat-%02d", i+1), i+1, nowStr, nowStr); err != nil {
			return err
		}
	}

	dishes := []string{
		"Masala Chai", "Paneer Tikka", "Butter Chicken", "Dal Makhani", "Jeera Rice", "Garlic Naan",
		"Chicken Biryani", "Cola", "Gulab Jamun", "Mango Lassi", "Veg Hakka Noodles", "Tandoori Roti",
		"Chilli Chicken", "Veg Manchurian", "Tomato Soup", "Raita", "Kulfi Falooda", "Filter Coffee",
		"Chana Masala", "Aloo Paratha", "Fish Curry", "Prawn Koliwada", "Palak Paneer", "Rogan Josh",
		"Kashmiri Pulao", "Lemon Soda", "Butter Naan", "Tandoori Chicken", "Veg Spring Roll", "Gajar Halwa",
	}
	adjectives := []string{
		"Homestyle", "Slow-Cooked", "Tandoor-Smoked", "Chef's Special", "Family-Size", "Street-Style",
		"Royal", "Spicy", "Creamy", "Crispy",
	}
	products := make([]string, 0, 200)
	for i := 1; i <= 200; i++ {
		id := fmt.Sprintf("prod-%03d", i)
		name := dishes[(i-1)%len(dishes)] + " " + adjectives[(i/len(dishes))%len(adjectives)]
		if i%17 == 0 {
			name = "Family Feast Platter with " + name + ", Saffron Rice, Cucumber Raita, Pickle and Two Desserts of Choice"
		}
		price := float64(60 + (i*37)%840)
		products = append(products, name)
		if _, err := tx.Exec(`INSERT INTO products (id, category_id, name, description, price, cost, sku,
			sale_unit, allow_fractional_quantity, weight_precision, is_active, sort_order, tax_type, tax_rate,
			tax_behavior, requires_kitchen, created_at, updated_at)
			VALUES (?, ?, ?, '', ?, 0, ?, 'each', 0, 3, 1, ?, 'none', 0, 'country_default', 1, ?, ?)`,
			id, fmt.Sprintf("cat-%02d", (i-1)%12+1), name, price, fmt.Sprintf("SKU-%03d", i), i, nowStr, nowStr); err != nil {
			return err
		}
	}

	floors := []string{"Ground Floor", "First Floor", "Rooftop Terrace"}
	sections := []string{"Window", "Garden", "Bar", "Main"}
	capacities := []int{2, 4, 4, 6, 8}
	tables := make([]string, 0, 30)
	for i := 1; i <= 30; i++ {
		id := fmt.Sprintf("tbl-%02d", i)
		tables = append(tables, id)
		status := "occupied"
		if i == 1 {
			status = "available"
		} else if i == 2 {
			status = "cleaning"
		} else if i == 3 {
			status = "reserved"
		}
		if _, err := tx.Exec(`INSERT INTO tables (id, number, capacity, status, floor, section, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)`, id, strconv.Itoa(i), capacities[(i-1)%len(capacities)], status,
			floors[(i-1)/10], sections[(i-1)%len(sections)], nowStr, nowStr); err != nil {
			return err
		}
	}

	// Item ids run through one counter so kitchen, detail and bill rows line up.
	itemID := 0
	insertItems := func(orderID int64, lines []galleryLine) (float64, error) {
		var total float64
		for _, l := range lines {
			itemID++
			subtotal := l.unit * float64(l.qty)
			total += subtotal
			if _, err := tx.Exec(`INSERT INTO order_items (id, order_id, product_id, product_name, unit_price,
				quantity, subtotal, tax_amount, total, status, special_instructions, requires_kitchen, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, 1, ?, ?)`,
				itemID, orderID, l.productID, l.name, l.unit, l.qty, subtotal, subtotal, l.status, l.note, l.createdAt, l.createdAt); err != nil {
				return 0, err
			}
		}
		return total, nil
	}

	// Order 1 is the open, unpaid bill the Split screen opens (billID=1).
	splitLines := []galleryLine{
		{"prod-001", products[0], 60, 2, "pending", "", nowStr},
		{"prod-013", products[12], 140, 1, "preparing", "Less spicy, no onion", nowStr},
		{"prod-025", products[24], 220, 1, "ready", "Birthday candle on the side", nowStr},
		{"prod-037", products[36], 300, 1, "pending", "Pack sauces separately", nowStr},
	}
	if _, err := tx.Exec(`INSERT INTO orders (id, order_number, table_id, type, status, guest_count,
		special_instructions, subtotal, tax_amount, discount_amount, total, checkout_stage, created_at, updated_at)
		VALUES (1, 'ORD-9001', 'tbl-04', 'dine_in', 'pending', 4, 'Window seat, no nuts', 0, 0, 0, 0, 'awaiting_payment', ?, ?)`,
		nowStr, nowStr); err != nil {
		return err
	}
	splitTotal, err := insertItems(1, splitLines)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE orders SET subtotal = ?, total = ? WHERE id = 1`, splitTotal, splitTotal); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO bills (id, bill_number, order_id, subtotal, tax_amount, total,
		paid_amount, balance, payment_status, created_at, updated_at)
		VALUES (1, 'INV-9001', 1, ?, 0, ?, 0, ?, 'unpaid', ?, ?)`,
		splitTotal, splitTotal, splitTotal, nowStr, nowStr); err != nil {
		return err
	}

	// Orders 2..40 are 39 more open kitchen tickets: tables 5..30 then takeaway.
	statuses := []string{"pending", "preparing", "ready"}
	for i := 2; i <= 40; i++ {
		tableID := ""
		tableName := ""
		orderType := "takeaway"
		if i <= 27 {
			tableID = tables[i+2] // tbl-05 .. tbl-30
			tableName = strconv.Itoa(i + 3)
			orderType = "dine_in"
		}
		stamp := now.Add(-time.Duration(i*7) * time.Minute).Format("2006-01-02 15:04:05")
		note := ""
		if i%3 == 0 {
			note = "No dairy, allergy in the party"
		}
		if _, err := tx.Exec(`INSERT INTO orders (id, order_number, table_id, type, status, guest_count,
			special_instructions, subtotal, tax_amount, discount_amount, total, checkout_stage, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 2, ?, 0, 0, 0, 0, 'building', ?, ?)`,
			i, fmt.Sprintf("ORD-%04d", 9000+i), nullableString(tableID), orderType, statuses[i%3], note, stamp, stamp); err != nil {
			return err
		}
		lines := []galleryLine{
			{fmt.Sprintf("prod-%03d", (i*3)%200+1), products[(i*3)%200], float64(120 + i*5), 1 + i%3, statuses[i%3], "", stamp},
			{fmt.Sprintf("prod-%03d", (i*7)%200+1), products[(i*7)%200], float64(90 + i*3), 1, statuses[(i+1)%3], "Extra napkins", stamp},
		}
		total, err := insertItems(int64(i), lines)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE orders SET subtotal = ?, total = ? WHERE id = ?`, total, total, i); err != nil {
			return err
		}
		if tableID != "" {
			_ = tableName
		}
	}

	// Orders 41..540 are 500 past orders; 30 of them are today so the Orders
	// list is dense on its default Today filter.
	for k := 0; k < 500; k++ {
		id := 41 + k
		var stamp time.Time
		if k < 30 {
			stamp = now.Add(-time.Duration(k*13+1) * time.Minute)
		} else {
			stamp = now.Add(-time.Duration(24*(k%90)+k%24) * time.Hour)
		}
		ts := stamp.Format("2006-01-02 15:04:05")
		status := "completed"
		if k%50 == 49 {
			status = "cancelled"
		}
		orderType := "takeaway"
		var tableID any
		if k%4 == 0 {
			orderType = "dine_in"
			tableID = tables[k%30]
		}
		if _, err := tx.Exec(`INSERT INTO orders (id, order_number, table_id, type, status, subtotal,
			tax_amount, discount_amount, total, checkout_stage, completed_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 0, 0, 0, 0, 'paid', ?, ?, ?)`,
			id, fmt.Sprintf("ORD-%04d", id), tableID, orderType, status, ts, ts, ts); err != nil {
			return err
		}
		lines := make([]galleryLine, 0, 4)
		count := 1 + k%4
		for j := 0; j < count; j++ {
			pi := (k*3 + j*11) % 200
			lines = append(lines, galleryLine{
				fmt.Sprintf("prod-%03d", pi+1), products[pi], float64(80 + (pi*17)%400), 1 + (k+j)%3,
				"served", "", ts,
			})
		}
		total, err := insertItems(int64(id), lines)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE orders SET subtotal = ?, total = ? WHERE id = ?`, total, total, id); err != nil {
			return err
		}
		paid := status == "completed"
		paidAmount, balance := 0.0, total
		paymentStatus := "unpaid"
		var details any
		var paidAt any
		if paid {
			paidAmount, balance, paymentStatus = total, 0, "paid"
			paidAt = ts
			method := "cash"
			if k%3 == 0 {
				method = "card"
			}
			details = fmt.Sprintf(`[{"amount":%g,"method":%q,"timestamp":%q}]`, total, method, ts)
		}
		if _, err := tx.Exec(`INSERT INTO bills (id, bill_number, order_id, subtotal, tax_amount, total,
			paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, fmt.Sprintf("INV-%04d", id), id, total, total, paidAmount, balance, paymentStatus, details, paidAt, ts, ts); err != nil {
			return err
		}
	}

	// One open cash shift for the owner, so Cash shows the close-shift form.
	if _, err := tx.Exec(`INSERT INTO cash_sessions (opened_by, opened_by_name, opened_at, opening_float_cents, status)
		VALUES (?, 'Demo Owner', ?, 500000, 'open')`, galleryOwner, now.Add(-2*time.Hour).Format("2006-01-02 15:04:05")); err != nil {
		return err
	}
	return tx.Commit()
}

type galleryLine struct {
	productID string
	name      string
	unit      float64
	qty       int
	status    string
	note      string
	createdAt string
}

func nullableString(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

// galleryKitchenTickets reads up to 20 open kitchen tickets from the seeded
// DB. A missing DB returns an error, which KitchenCore shows in its banner.
func galleryKitchenTickets() ([]KitchenTicket, error) {
	p := galleryDBPath()
	if _, err := os.Stat(p); err != nil {
		return nil, fmt.Errorf("database not found at %s", p)
	}
	db, err := sql.Open("sqlite3", "file:"+p+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT o.id, COALESCE(o.order_number, ''), COALESCE(t.number, ''),
		COALESCE(o.special_instructions, ''), COALESCE(o.created_at, '')
		FROM orders o LEFT JOIN tables t ON t.id = o.table_id
		WHERE o.status IN ('pending', 'preparing', 'ready')
		ORDER BY o.created_at DESC, o.id DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	var out []KitchenTicket
	for rows.Next() {
		var t KitchenTicket
		if err := rows.Scan(&t.ID, &t.OrderNumber, &t.TableName, &t.OrderNotes, &t.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		items, err := db.Query(`SELECT id, COALESCE(product_name, ''), COALESCE(quantity, 1),
			COALESCE(status, 'pending'), COALESCE(special_instructions, '')
			FROM order_items WHERE order_id = ? ORDER BY id LIMIT 6`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for items.Next() {
			var it KitchenItem
			if err := items.Scan(&it.ID, &it.ProductName, &it.Quantity, &it.Status, &it.SpecialInstructions); err != nil {
				items.Close()
				return nil, err
			}
			out[i].Items = append(out[i].Items, it)
		}
		if err := items.Err(); err != nil {
			items.Close()
			return nil, err
		}
		items.Close()
	}
	return out, nil
}
