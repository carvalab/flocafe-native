// Package tables ports FloCafe's table floor, table management, manual status,
// archive, move-order and held-order writes (main/routes/tables.ts,
// main/routes/held-orders.ts). Every tables.status write goes through
// app/flows Table.
package tables

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"app/flows"
	"app/perm"
	"app/store"
)

const (
	permView = "tables.view"
	permEdit = "tables.manage"
	permMove = "tables.orders.move"
)

type OrderItem struct {
	ID          int64
	ProductName string
	Quantity    int
	Status      string
}

type ActiveOrder struct {
	ID          int64
	OrderNumber string
	Status      string
	Total       float64
	CreatedAt   string
	Items       []OrderItem
}

type Table struct {
	ID                      string
	Number                  string
	Name                    string
	Capacity                int
	Status                  string
	Floor                   string
	Section                 string
	Active                  bool
	Held                    bool
	ReservationCustomerID   string
	ReservationCustomerName string
	SeatedAt                string
	ActiveOrder             *ActiveOrder
}

type TableInput struct {
	ID       string
	Number   string
	Name     string
	Capacity int
	Floor    string
	Section  string
}

func newID(prefix string) string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return prefix + "00000000"
	}
	return prefix + hex.EncodeToString(b[:])
}

func hasColumn(db *sql.DB, table, column string) bool {
	cols, err := store.ColumnSet(db, table)
	return err == nil && cols[column]
}

func nullable(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return s
}

func tableNumber(in TableInput) string {
	n := strings.TrimSpace(in.Number)
	if n == "" {
		n = strings.TrimSpace(in.Name)
	}
	return n
}

// List ports GET /api/tables (main/routes/tables.ts:129-223): every table by
// number, with its active order and reservation customer when the columns
// exist. The MVP does not enforce customers.view on reservation details.
func List(actorID string) ([]Table, error) {
	if _, err := perm.Require(actorID, permView); err != nil {
		return nil, err
	}
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return listTables(db, "")
}

func listTables(db *sql.DB, onlyID string) ([]Table, error) {
	hasReservation := hasColumn(db, "tables", "reservation_customer_id")
	reservationSel := "''"
	if hasReservation {
		reservationSel = "COALESCE(reservation_customer_id, '')"
	}
	query := `SELECT id, number, COALESCE(capacity, 4), COALESCE(status, 'available'),
		COALESCE(floor, ''), COALESCE(section, ''), COALESCE(is_active, 1), ` + reservationSel + `
		FROM tables`
	args := []any{}
	if onlyID != "" {
		query += ` WHERE id = ?`
		args = append(args, onlyID)
	}
	query += ` ORDER BY number`
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	out := []Table{}
	for rows.Next() {
		var t Table
		var active int
		if err := rows.Scan(&t.ID, &t.Number, &t.Capacity, &t.Status, &t.Floor, &t.Section,
			&active, &t.ReservationCustomerID); err != nil {
			rows.Close()
			return nil, err
		}
		t.Name = t.Number
		t.Active = active != 0
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	heldIDs := map[string]bool{}
	hrows, err := db.Query(`SELECT DISTINCT table_id FROM held_orders`)
	if err != nil {
		return nil, err
	}
	for hrows.Next() {
		var id string
		if err := hrows.Scan(&id); err != nil {
			hrows.Close()
			return nil, err
		}
		heldIDs[id] = true
	}
	if err := hrows.Err(); err != nil {
		hrows.Close()
		return nil, err
	}
	hrows.Close()

	for i := range out {
		t := &out[i]
		t.Held = heldIDs[t.ID]
		order, err := activeOrderForTable(db, t.ID)
		if err != nil {
			return nil, err
		}
		t.ActiveOrder = order
		if order != nil {
			t.SeatedAt = order.CreatedAt
		}
		if t.Status == "reserved" && t.ReservationCustomerID != "" {
			var name string
			if err := db.QueryRow(`SELECT COALESCE(name, '') FROM customers WHERE id = ?`,
				t.ReservationCustomerID).Scan(&name); err == nil {
				t.ReservationCustomerName = name
			}
		}
	}
	return out, nil
}

func activeOrderForTable(db *sql.DB, tableID string) (*ActiveOrder, error) {
	var o ActiveOrder
	err := db.QueryRow(`SELECT id, COALESCE(order_number, ''), COALESCE(status, ''),
		COALESCE(total, 0), COALESCE(created_at, '')
		FROM orders WHERE table_id = ? AND status NOT IN ('completed', 'cancelled')
		ORDER BY created_at DESC, id DESC LIMIT 1`, tableID).
		Scan(&o.ID, &o.OrderNumber, &o.Status, &o.Total, &o.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, COALESCE(product_name, ''), COALESCE(quantity, 0),
		COALESCE(status, 'pending') FROM order_items
		WHERE order_id = ? AND COALESCE(status, 'pending') NOT IN
			('cancelled', 'voided', 'void_adjustment', 'refunded')
		ORDER BY id`, o.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var it OrderItem
		if err := rows.Scan(&it.ID, &it.ProductName, &it.Quantity, &it.Status); err != nil {
			return nil, err
		}
		o.Items = append(o.Items, it)
	}
	return &o, rows.Err()
}

func getTable(actorID, id string) (Table, error) {
	if _, err := perm.Require(actorID, permView); err != nil {
		return Table{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Table{}, err
	}
	defer db.Close()
	rows, err := listTables(db, id)
	if err != nil {
		return Table{}, err
	}
	if len(rows) == 0 {
		return Table{}, errors.New("Table not found")
	}
	return rows[0], nil
}

// Create ports POST /api/tables (main/routes/tables.ts:335-426).
func Create(actorID string, in TableInput) (Table, error) {
	if _, err := perm.Require(actorID, permEdit); err != nil {
		return Table{}, err
	}
	number := tableNumber(in)
	if number == "" {
		return Table{}, errors.New("Table number is required")
	}
	capacity := in.Capacity
	if capacity == 0 {
		capacity = 4 // FloCafe defaults capacity to 4 when omitted (tables.ts:346)
	}
	if capacity < 1 {
		return Table{}, errors.New("Capacity must be a positive whole number")
	}
	db, err := store.Open()
	if err != nil {
		return Table{}, err
	}
	defer db.Close()
	var existingActive int
	err = db.QueryRow(`SELECT COALESCE(is_active, 1) FROM tables WHERE number = ?`, number).Scan(&existingActive)
	if err == nil {
		if existingActive == 0 {
			return Table{}, fmt.Errorf("Table %s already exists but is deactivated. Please reactivate it from the list.", number)
		}
		return Table{}, errors.New("Table number already exists")
	}
	if err != sql.ErrNoRows {
		return Table{}, err
	}
	now := store.NowDB()
	id := newID("tbl-")
	cols := []string{"id", "number", "capacity", "floor", "section", "created_at", "updated_at"}
	vals := []any{id, number, capacity, nullable(in.Floor), nullable(in.Section), now, now}
	tableCols, _ := store.ColumnSet(db, "tables")
	for _, c := range []string{"position_x", "position_y", "kitchen_station_id"} {
		if tableCols[c] {
			cols = append(cols, c)
			vals = append(vals, nil)
		}
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
	if _, err := db.Exec(`INSERT INTO tables (`+strings.Join(cols, ", ")+`) VALUES (`+marks+`)`, vals...); err != nil {
		return Table{}, err
	}
	return getTable(actorID, id)
}

// Update ports PUT /api/tables/:id (main/routes/tables.ts:489-589).
func Update(actorID string, in TableInput) (Table, error) {
	if _, err := perm.Require(actorID, permEdit); err != nil {
		return Table{}, err
	}
	number := tableNumber(in)
	if number == "" {
		return Table{}, errors.New("Table number is required")
	}
	if in.Capacity < 1 {
		return Table{}, errors.New("Capacity must be a positive whole number")
	}
	db, err := store.Open()
	if err != nil {
		return Table{}, err
	}
	defer db.Close()
	var oldNumber, oldFloor string
	err = db.QueryRow(`SELECT number, COALESCE(floor, '') FROM tables WHERE id = ?`, in.ID).
		Scan(&oldNumber, &oldFloor)
	if err == sql.ErrNoRows {
		return Table{}, errors.New("Table not found")
	}
	if err != nil {
		return Table{}, err
	}
	var dup int
	err = db.QueryRow(`SELECT 1 FROM tables WHERE number = ? AND id != ?`, number, in.ID).Scan(&dup)
	if err == nil {
		return Table{}, errors.New("Table number already exists")
	}
	if err != sql.ErrNoRows {
		return Table{}, err
	}
	now := store.NowDB()
	newFloor := strings.TrimSpace(in.Floor)
	sets := []string{"number = ?", "capacity = ?", "floor = ?", "section = ?", "updated_at = ?"}
	args := []any{number, in.Capacity, nullable(newFloor), nullable(in.Section), now}
	tableCols, _ := store.ColumnSet(db, "tables")
	if newFloor != strings.TrimSpace(oldFloor) {
		// FloCafe frontend clears position when the floor changes (tables/page.tsx:312).
		if tableCols["position_x"] {
			sets = append(sets, "position_x = NULL")
		}
		if tableCols["position_y"] {
			sets = append(sets, "position_y = NULL")
		}
	}
	args = append(args, in.ID)
	if _, err := db.Exec(`UPDATE tables SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
		return Table{}, err
	}
	return getTable(actorID, in.ID)
}

// Deactivate ports POST /api/tables/:id/deactivate (tables.ts:591-648):
// is_active=0, status available through the Table machine, reservation cleared.
func Deactivate(actorID, id string) error {
	if _, err := perm.Require(actorID, permEdit); err != nil {
		return err
	}
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	hasReservation := hasColumn(db, "tables", "reservation_customer_id")
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer flows.Rollback(tx)
	var one int
	err = tx.QueryRow(`SELECT 1 FROM tables WHERE id = ?`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return errors.New("Table not found")
	}
	if err != nil {
		return err
	}
	now := store.NowDB()
	if _, err := flows.TableArchive(context.Background(), tx, id, now); err != nil {
		return err
	}
	sets := []string{"is_active = 0", "updated_at = ?"}
	if hasReservation {
		sets = append(sets, "reservation_customer_id = NULL")
	}
	if _, err := tx.Exec(`UPDATE tables SET `+strings.Join(sets, ", ")+` WHERE id = ?`, now, id); err != nil {
		return err
	}
	// Not ported: revokeTableCode (table QR) and the audit_log row (tables.ts:632-638).
	return flows.Commit(tx)
}

// Reactivate ports POST /api/tables/:id/reactivate (tables.ts:650-683).
func Reactivate(actorID, id string) error {
	if _, err := perm.Require(actorID, permEdit); err != nil {
		return err
	}
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	var active int
	err = db.QueryRow(`SELECT COALESCE(is_active, 1) FROM tables WHERE id = ?`, id).Scan(&active)
	if err == sql.ErrNoRows {
		return errors.New("Table not found")
	}
	if err != nil {
		return err
	}
	if active == 1 {
		return errors.New("Already active")
	}
	_, err = db.Exec(`UPDATE tables SET is_active = 1, updated_at = ? WHERE id = ?`, store.NowDB(), id)
	return err
}

// SetStatus ports PATCH /api/tables/:id/status (tables.ts:832-943).
func SetStatus(actorID, id, status, reservationCustomerID string) error {
	if _, err := perm.Require(actorID, permEdit); err != nil {
		return err
	}
	reserved := []string{"available", "occupied", "reserved", "cleaning", "held"}
	valid := false
	for _, s := range reserved {
		if s == status {
			valid = true
			break
		}
	}
	if status == "" {
		return errors.New("Status is required")
	}
	if !valid {
		return errors.New("Invalid status. Use: available, occupied, reserved, cleaning, held")
	}
	reservationCustomerID = strings.TrimSpace(reservationCustomerID)
	if status != "reserved" && reservationCustomerID != "" {
		return errors.New("A reservation customer can only be set for a reserved table")
	}
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tableCols, _ := store.ColumnSet(db, "tables")
	customerCols, _ := store.ColumnSet(db, "customers")
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer flows.Rollback(tx)
	var one int
	err = tx.QueryRow(`SELECT 1 FROM tables WHERE id = ?`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return errors.New("Table not found")
	}
	if err != nil {
		return err
	}
	if reservationCustomerID != "" {
		query := `SELECT id FROM customers WHERE id = ?`
		if customerCols["is_active"] {
			query += ` AND is_active = 1`
		}
		if err := tx.QueryRow(query, reservationCustomerID).Scan(&one); err == sql.ErrNoRows {
			return errors.New("Reservation customer was not found or is inactive")
		} else if err != nil {
			return err
		}
	}
	now := store.NowDB()
	if _, err := flows.TableSetStatus(context.Background(), tx, id, status, now); err != nil {
		return err
	}
	if status == "reserved" && tableCols["reservation_customer_id"] {
		if _, err := tx.Exec(`UPDATE tables SET reservation_customer_id = ? WHERE id = ?`,
			nullable(reservationCustomerID), id); err != nil {
			return err
		}
	}
	// Not ported: the audit_log row (tables.ts:923-930).
	return flows.Commit(tx)
}

// MoveOrder ports POST /api/tables/:id/move-order (tables.ts:685-830).
func MoveOrder(actorID, sourceID, targetID string, orderID int64) error {
	if _, err := perm.Require(actorID, permMove); err != nil {
		return err
	}
	if strings.TrimSpace(targetID) == "" {
		return errors.New("target_table_id is required")
	}
	if targetID == sourceID {
		return errors.New("Order is already on this table")
	}
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer flows.Rollback(tx)
	var isActive int
	if err := tx.QueryRow(`SELECT COALESCE(is_active, 1) FROM tables WHERE id = ?`, sourceID).Scan(&isActive); err == sql.ErrNoRows {
		return errors.New("Source table not found")
	} else if err != nil {
		return err
	}
	var targetActive int
	var targetStatus string
	if err := tx.QueryRow(`SELECT COALESCE(is_active, 1), COALESCE(status, 'available') FROM tables WHERE id = ?`,
		targetID).Scan(&targetActive, &targetStatus); err == sql.ErrNoRows {
		return errors.New("Target table not found")
	} else if err != nil {
		return err
	}
	if targetActive == 0 {
		return errors.New("Target table is not active")
	}
	query := `SELECT id FROM orders WHERE table_id = ? AND status NOT IN ('completed', 'cancelled')`
	args := []any{sourceID}
	if orderID > 0 {
		query += ` AND id = ?`
		args = append(args, orderID)
	}
	query += ` ORDER BY created_at DESC LIMIT 1`
	var moveOrderID int64
	if err := tx.QueryRow(query, args...).Scan(&moveOrderID); err == sql.ErrNoRows {
		if orderID > 0 {
			return errors.New("Active order not found on source table")
		}
		return errors.New("Source table has no active order")
	} else if err != nil {
		return err
	}
	var one int
	if err := tx.QueryRow(`SELECT 1 FROM orders WHERE table_id = ? AND status NOT IN ('completed', 'cancelled') LIMIT 1`,
		targetID).Scan(&one); err == nil {
		return errors.New("Target table already has an active order")
	} else if err != sql.ErrNoRows {
		return err
	}
	if err := tx.QueryRow(`SELECT 1 FROM held_orders WHERE table_id = ? LIMIT 1`, targetID).Scan(&one); err == nil {
		return errors.New("Target table has a held order")
	} else if err != sql.ErrNoRows {
		return err
	}
	if targetStatus == "held" {
		return errors.New("Target table has a held order")
	}
	if targetStatus == "reserved" {
		return errors.New("Target table is reserved")
	}
	now := store.NowDB()
	if _, err := tx.Exec(`UPDATE orders SET table_id = ?, updated_at = ? WHERE id = ?`,
		targetID, now, moveOrderID); err != nil {
		return err
	}
	if _, err := flows.ReleaseTableIfUnoccupied(context.Background(), tx, sourceID, now); err != nil {
		return err
	}
	if _, err := flows.TableOccupy(context.Background(), tx, targetID, now); err != nil {
		return err
	}
	// Not ported: the audit row and the KDS update event (tables.ts:787-802).
	return flows.Commit(tx)
}

// RenameFloor ports PATCH /api/tables/floors/:name (tables.ts:250-293).
func RenameFloor(actorID, oldName, newName string) (int64, error) {
	if _, err := perm.Require(actorID, permEdit); err != nil {
		return 0, err
	}
	oldName = strings.TrimSpace(oldName)
	newName = strings.TrimSpace(newName)
	if oldName == "" || newName == "" {
		return 0, errors.New("Floor name is required")
	}
	if oldName == newName {
		return 0, nil
	}
	db, err := store.Open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	res, err := db.Exec(`UPDATE tables SET floor = ?, updated_at = ? WHERE floor = ?`,
		newName, store.NowDB(), oldName)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteFloor ports DELETE /api/tables/floors/:name (tables.ts:295-333).
func DeleteFloor(actorID, name string) (int64, error) {
	if _, err := perm.Require(actorID, permEdit); err != nil {
		return 0, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("Floor name is required")
	}
	db, err := store.Open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	now := store.NowDB()
	sets := []string{"floor = NULL", "updated_at = ?"}
	args := []any{now}
	tableCols, _ := store.ColumnSet(db, "tables")
	if tableCols["position_x"] {
		sets = append([]string{"position_x = NULL"}, sets...)
	}
	if tableCols["position_y"] {
		sets = append([]string{"position_y = NULL"}, sets...)
	}
	args = append(args, name)
	res, err := db.Exec(`UPDATE tables SET `+strings.Join(sets, ", ")+` WHERE floor = ?`, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
