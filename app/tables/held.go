package tables

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"app/flows"
	"app/perm"
	"app/store"
)

// HeldInput is the held-order write input (main/routes/held-orders.ts:170-214).
type HeldInput struct {
	TableID          string
	Items            string
	CustomerID       string
	GuestCount       int
	OrderNotes       string
	WaivedChargeIDs  []string
	OptedInChargeIDs []string
}

// HeldOrder is one stored held cart (main/routes/held-orders.ts:216-243).
type HeldOrder struct {
	ID               string
	TableID          string
	Items            []any
	CustomerID       any
	GuestCount       int
	OrderNotes       string
	WaivedChargeIDs  []string
	OptedInChargeIDs []string
	HeldAt           string
}

type HeldOrdersPage struct {
	Orders       []HeldOrder
	SkippedCount int
}

var chargeIDPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

const (
	maxHeldItems         = 100
	maxHeldIdentifier    = 128
	maxCartLineID        = 2048
	maxChargeIDLength    = 64
	maxChargeDefinitions = 50
)

func heldIdentifier(v any) bool {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x) != "" && len(x) <= maxHeldIdentifier
	case float64:
		return x > 0 && x == math.Trunc(x) && x <= 9007199254740991
	case int:
		return x > 0
	}
	return false
}

func identifierText(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatInt(int64(x), 10)
	case int:
		return strconv.Itoa(x)
	}
	return ""
}

func noteLimit(db *sql.DB, key string, fallback int) int {
	m, err := store.ReadSettings(db)
	if err != nil {
		return fallback
	}
	n, err := strconv.Atoi(strings.TrimSpace(m[key]))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func validateNote(db *sql.DB, key string, fallback int, notes, label string) error {
	if notes == "" {
		return nil
	}
	limit := noteLimit(db, key, fallback)
	if len([]rune(notes)) > limit {
		return fmt.Errorf("%s exceed maximum length of %d characters", label, limit)
	}
	return nil
}

// validateFractional ports validateProductQuantity (main/routes/orders-validation.ts:183-216)
// for a fractional held-order line.
func validateFractional(db *sql.DB, prodID any, qty float64) error {
	cols, _ := store.ColumnSet(db, "products")
	query := `SELECT COALESCE(name, ''), COALESCE(sale_unit, 'each'),
		COALESCE(allow_fractional_quantity, 0), COALESCE(weight_precision, 3)
		FROM products WHERE id = ?`
	if cols["deleted_at"] {
		query += ` AND deleted_at IS NULL`
	}
	var name, saleUnit string
	var allow, precision int
	err := db.QueryRow(query, identifierText(prodID)).Scan(&name, &saleUnit, &allow, &precision)
	if err == sql.ErrNoRows {
		return errors.New("Fractional held-order items must reference a catalog product")
	}
	if err != nil {
		return err
	}
	productName := name
	if productName == "" {
		productName = "product"
	}
	units := map[string]bool{"kg": true, "g": true, "lb": true, "ml": true, "cl": true, "l": true, "fl oz": true, "oz": true}
	if !units[saleUnit] || allow != 1 {
		return fmt.Errorf("Invalid quantity for %s: fractional quantities are not allowed", productName)
	}
	if precision < 0 {
		precision = 0
	}
	if precision > 4 {
		precision = 4
	}
	scale := math.Pow(10, float64(precision))
	if math.Abs(qty*scale-math.Round(qty*scale)) > 1e-8 {
		return fmt.Errorf("Invalid quantity for %s: use at most %d decimal places", productName, precision)
	}
	return nil
}

// validateHeldItem ports validateHeldOrderItem (main/routes/held-orders.ts:66-102).
func validateHeldItem(db *sql.DB, raw any) error {
	item, ok := raw.(map[string]any)
	if !ok {
		return errors.New("Each held-order item must have a valid id")
	}
	id, ok := item["id"].(string)
	if !ok || id == "" || len(id) > maxCartLineID {
		return errors.New("Each held-order item must have a valid id")
	}
	product, ok := item["product"].(map[string]any)
	if !ok || !heldIdentifier(product["id"]) {
		return errors.New("Each held-order item must have a valid product")
	}
	qty, ok := item["quantity"].(float64)
	if !ok || math.IsNaN(qty) || math.IsInf(qty, 0) || qty <= 0 {
		return errors.New("Each held-order item must have a positive quantity")
	}
	if qty != math.Trunc(qty) {
		if err := validateFractional(db, product["id"], qty); err != nil {
			return err
		}
	}
	addonsRaw, present := item["addons"]
	addons, ok := addonsRaw.([]any)
	if !present || !ok {
		return errors.New("Held-order item addons must be an array of valid addons")
	}
	for _, addon := range addons {
		a, ok := addon.(map[string]any)
		if !ok || !heldIdentifier(a["id"]) {
			return errors.New("Held-order item addons must be an array of valid addons")
		}
	}
	if rawInstructions, present := item["special_instructions"]; present {
		instructions, ok := rawInstructions.(string)
		if !ok {
			return errors.New("Item special instructions must be a string")
		}
		if err := validateNote(db, "max_item_notes_length", 100, instructions, "Item notes"); err != nil {
			return err
		}
	}
	return nil
}

// sanitizeChargeSelection ports sanitizeChargeSelection (main/routes/held-orders.ts:113-132).
func sanitizeChargeSelection(ids []string, field string) ([]string, error) {
	if len(ids) > maxChargeDefinitions {
		return nil, fmt.Errorf("%s must contain at most %d charge ids", field, maxChargeDefinitions)
	}
	out := []string{}
	for _, id := range ids {
		if id == "" || len(id) > maxChargeIDLength || !chargeIDPattern.MatchString(id) {
			return nil, fmt.Errorf("%s must contain valid charge ids", field)
		}
		seen := false
		for _, existing := range out {
			if existing == id {
				seen = true
				break
			}
		}
		if !seen {
			out = append(out, id)
		}
	}
	return out, nil
}

// parseStoredChargeSelection ports parseStoredChargeSelection: a damaged
// selection degrades to no choices (main/routes/held-orders.ts:135-143).
func parseStoredChargeSelection(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return []string{}
	}
	out, err := sanitizeChargeSelection(ids, "stored charge selection")
	if err != nil {
		return []string{}
	}
	return out
}

// ListHeldOrders ports GET /api/held-orders (main/routes/held-orders.ts:245-280).
func ListHeldOrders(actorID string) (HeldOrdersPage, error) {
	if _, err := perm.Require(actorID, "held-orders.manage"); err != nil {
		return HeldOrdersPage{}, err
	}
	db, err := store.Open()
	if err != nil {
		return HeldOrdersPage{}, err
	}
	defer db.Close()
	cols, _ := store.ColumnSet(db, "held_orders")
	waivedExpr, optedExpr := "''", "''"
	if cols["waived_charge_ids"] {
		waivedExpr = "COALESCE(waived_charge_ids, '')"
	}
	if cols["opted_in_charge_ids"] {
		optedExpr = "COALESCE(opted_in_charge_ids, '')"
	}
	rows, err := db.Query(`SELECT id, table_id, items, customer_id, guest_count,
		COALESCE(order_notes, ''), ` + waivedExpr + `, ` + optedExpr + `, COALESCE(created_at, '')
		FROM held_orders ORDER BY updated_at DESC`)
	if err != nil {
		return HeldOrdersPage{}, err
	}
	defer rows.Close()
	page := HeldOrdersPage{Orders: []HeldOrder{}}
	for rows.Next() {
		var id, tableID, itemsJSON, orderNotes, waivedRaw, optedRaw, createdAt string
		var customerID sql.NullString
		var guestCount sql.NullInt64
		if err := rows.Scan(&id, &tableID, &itemsJSON, &customerID, &guestCount,
			&orderNotes, &waivedRaw, &optedRaw, &createdAt); err != nil {
			return HeldOrdersPage{}, err
		}
		order, ok := parseStoredHeldOrder(id, tableID, itemsJSON, customerID, guestCount,
			orderNotes, waivedRaw, optedRaw, createdAt)
		if !ok {
			page.SkippedCount++
			continue
		}
		page.Orders = append(page.Orders, order)
	}
	return page, rows.Err()
}

// parseStoredHeldOrder ports parseStoredHeldOrder (main/routes/held-orders.ts:216-243).
func parseStoredHeldOrder(id, tableID, itemsJSON string, customerID sql.NullString,
	guestCount sql.NullInt64, orderNotes, waivedRaw, optedRaw, createdAt string) (HeldOrder, bool) {
	var items []any
	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil {
		return HeldOrder{}, false
	}
	if len(items) == 0 || len(items) > maxHeldItems {
		return HeldOrder{}, false
	}
	for _, it := range items {
		if _, ok := it.(map[string]any); !ok {
			return HeldOrder{}, false
		}
	}
	guests := 1
	if guestCount.Valid && guestCount.Int64 > 0 {
		guests = int(guestCount.Int64)
	}
	var customer any
	if customerID.Valid {
		customer = customerID.String
	}
	return HeldOrder{
		ID: id, TableID: tableID, Items: items, CustomerID: customer, GuestCount: guests,
		OrderNotes: orderNotes, WaivedChargeIDs: parseStoredChargeSelection(waivedRaw),
		OptedInChargeIDs: parseStoredChargeSelection(optedRaw), HeldAt: createdAt,
	}, true
}

// SaveHeldOrder ports POST /api/held-orders (main/routes/held-orders.ts:282-390):
// validate the cart, store the held row and write held through the Table machine.
func SaveHeldOrder(actorID string, in HeldInput) (string, error) {
	if _, err := perm.Require(actorID, "held-orders.manage"); err != nil {
		return "", err
	}
	tableID := in.TableID
	if strings.TrimSpace(tableID) == "" || len(tableID) > maxHeldIdentifier {
		return "", errors.New("tableId must be a non-empty string")
	}
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	var items []any
	if err := json.Unmarshal([]byte(in.Items), &items); err != nil || len(items) == 0 || len(items) > maxHeldItems {
		return "", errors.New("items must contain between 1 and 100 items")
	}
	for _, item := range items {
		if err := validateHeldItem(db, item); err != nil {
			return "", err
		}
	}
	customerID := strings.TrimSpace(in.CustomerID)
	if customerID != "" && (strings.TrimSpace(customerID) == "" || len(customerID) > maxHeldIdentifier) {
		return "", errors.New("customerId must be a valid identifier")
	}
	guestCount := in.GuestCount
	if guestCount == 0 {
		guestCount = 1
	}
	if guestCount < 1 {
		return "", errors.New("guestCount must be a positive integer")
	}
	if err := validateNote(db, "max_order_notes_length", 200, in.OrderNotes, "Order notes"); err != nil {
		return "", err
	}
	waived, err := sanitizeChargeSelection(in.WaivedChargeIDs, "waivedChargeIds")
	if err != nil {
		return "", err
	}
	opted, err := sanitizeChargeSelection(in.OptedInChargeIDs, "optedInChargeIds")
	if err != nil {
		return "", err
	}
	waivedJSON, _ := json.Marshal(waived)
	optedJSON, _ := json.Marshal(opted)
	itemsJSON, _ := json.Marshal(items)

	heldCols, _ := store.ColumnSet(db, "held_orders")
	customerCols, _ := store.ColumnSet(db, "customers")
	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer flows.Rollback(tx)
	var active int
	err = tx.QueryRow(`SELECT COALESCE(is_active, 1) FROM tables WHERE id = ?`, tableID).Scan(&active)
	if err == sql.ErrNoRows || (err == nil && active != 1) {
		return "", errors.New("Selected table is no longer available")
	}
	if err != nil {
		return "", err
	}
	var one int
	if err := tx.QueryRow(`SELECT 1 FROM orders WHERE table_id = ? AND status NOT IN ('completed', 'cancelled') LIMIT 1`,
		tableID).Scan(&one); err == nil {
		return "", errors.New("Table already has an active order")
	} else if err != sql.ErrNoRows {
		return "", err
	}
	if customerID != "" {
		query := `SELECT 1 FROM customers WHERE id = ? AND COALESCE(is_active, 1) = 1`
		if customerCols["anonymized_at"] {
			query += ` AND anonymized_at IS NULL`
		}
		err := tx.QueryRow(query, customerID).Scan(&one)
		if err == sql.ErrNoRows {
			return "", errors.New("Selected customer is no longer available")
		}
		if err != nil {
			return "", err
		}
	}
	now := store.NowDB()
	heldID := newID("ho-")
	var existingID string
	err = tx.QueryRow(`SELECT id FROM held_orders WHERE table_id = ?`, tableID).Scan(&existingID)
	if err == nil {
		sets := []string{"id = ?", "items = ?", "customer_id = ?", "guest_count = ?",
			"order_notes = ?", "updated_at = ?"}
		vals := []any{heldID, string(itemsJSON), nullable(customerID), guestCount, in.OrderNotes, now}
		if heldCols["waived_charge_ids"] {
			sets = append(sets, "waived_charge_ids = ?")
			vals = append(vals, string(waivedJSON))
		}
		if heldCols["opted_in_charge_ids"] {
			sets = append(sets, "opted_in_charge_ids = ?")
			vals = append(vals, string(optedJSON))
		}
		vals = append(vals, existingID)
		if _, err := tx.Exec(`UPDATE held_orders SET `+strings.Join(sets, ", ")+` WHERE id = ?`, vals...); err != nil {
			return "", err
		}
	} else if err == sql.ErrNoRows {
		cols := []string{"id", "table_id", "items", "customer_id", "guest_count", "order_notes", "created_at", "updated_at"}
		vals := []any{heldID, tableID, string(itemsJSON), nullable(customerID), guestCount, in.OrderNotes, now, now}
		if heldCols["waived_charge_ids"] {
			cols = append(cols, "waived_charge_ids")
			vals = append(vals, string(waivedJSON))
		}
		if heldCols["opted_in_charge_ids"] {
			cols = append(cols, "opted_in_charge_ids")
			vals = append(vals, string(optedJSON))
		}
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
		if _, err := tx.Exec(`INSERT INTO held_orders (`+strings.Join(cols, ", ")+`) VALUES (`+marks+`)`, vals...); err != nil {
			return "", err
		}
	} else {
		return "", err
	}
	if _, err := flows.TableHold(context.Background(), tx, tableID, now); err != nil {
		return "", err
	}
	// Not ported: the audit row and domain event (held-orders.ts:363-372).
	if err := flows.Commit(tx); err != nil {
		return "", err
	}
	return heldID, nil
}

// DeleteHeldOrder ports DELETE /api/held-orders/:tableId (held-orders.ts:393-435).
// A missing expected id is a no-op. The table turns available only when its
// status is held.
func DeleteHeldOrder(actorID, tableID, expectedID string) (bool, error) {
	if _, err := perm.Require(actorID, "held-orders.manage"); err != nil {
		return false, err
	}
	if strings.TrimSpace(expectedID) == "" {
		return false, nil
	}
	db, err := store.Open()
	if err != nil {
		return false, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer flows.Rollback(tx)
	var existingID string
	err = tx.QueryRow(`SELECT id FROM held_orders WHERE table_id = ?`, tableID).Scan(&existingID)
	if err == sql.ErrNoRows || (err == nil && existingID != expectedID) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(`DELETE FROM held_orders WHERE table_id = ?`, tableID); err != nil {
		return false, err
	}
	if _, err := flows.TableClearHold(context.Background(), tx, tableID, store.NowDB()); err != nil {
		return false, err
	}
	if err := flows.Commit(tx); err != nil {
		return false, err
	}
	return true, nil
}
