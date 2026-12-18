package flows

import (
	"context"
	"database/sql"
	"strings"

	"app/machine"
	"app/store"
)

// TableCtx holds the facts FloCafe's table status guards read.
type TableCtx struct {
	HasHeldOrder   bool // a held_orders row exists for the table (main/db.ts:12661)
	HasActiveOrder bool // an order with status not completed/cancelled exists (main/routes/tables.ts:892)
	Inactive       bool // tables.is_active = 0 (main/routes/tables.ts:874)
}

func guardTableHeldOrder(c TableCtx, _ machine.Event) error {
	if !c.HasHeldOrder {
		// FloCafe main/db.ts:12661-12663 picks available when no held order exists.
		return machine.Reason{Code: "no_held_order", Message: "Table has no held order"}
	}
	return nil
}

func guardTableNoHeldOrder(c TableCtx, _ machine.Event) error {
	if c.HasHeldOrder {
		// FloCafe main/db.ts:12661-12663 picks held when a held order exists.
		return machine.Reason{Code: "held_order_exists", Message: "Table has a held order"}
	}
	return nil
}

func guardTableActive(c TableCtx, _ machine.Event) error {
	if c.Inactive {
		// FloCafe main/routes/tables.ts:874-878
		return machine.Reason{Code: "table_inactive", Message: "Cannot change status of a deactivated table"}
	}
	return nil
}

// guardTableManualStatus ports the PATCH /api/tables/:id/status guards:
// FloCafe main/routes/tables.ts:874-916.
func guardTableManualStatus(target string) func(TableCtx, machine.Event) error {
	return func(c TableCtx, e machine.Event) error {
		if err := guardTableActive(c, e); err != nil {
			return err
		}
		if c.HasActiveOrder && target != "occupied" {
			// FloCafe main/routes/tables.ts:891-896
			return machine.Reason{Code: "table_has_active_order", Message: "Cannot change table status while it has an active order"}
		}
		if c.HasHeldOrder && !c.HasActiveOrder && target != "held" {
			// FloCafe main/routes/tables.ts:898-903
			return machine.Reason{Code: "table_has_held_order", Message: "Cannot change table status while it has a held order"}
		}
		return nil
	}
}

func guardTableHold(c TableCtx, _ machine.Event) error {
	if c.Inactive {
		// FloCafe main/routes/held-orders.ts:272-278
		return machine.Reason{Code: "table_inactive", Message: "Selected table is no longer available"}
	}
	if c.HasActiveOrder {
		// FloCafe main/routes/held-orders.ts:283-288
		return machine.Reason{Code: "table_has_active_order", Message: "Table already has an active order"}
	}
	return nil
}

func guardTableArchive(c TableCtx, _ machine.Event) error {
	if c.Inactive {
		// FloCafe main/routes/tables.ts:604-606
		return machine.Reason{Code: "table_inactive", Message: "Already deactivated"}
	}
	if c.HasActiveOrder {
		// FloCafe main/routes/tables.ts:608-615
		return machine.Reason{Code: "table_has_active_order", Message: "Cannot deactivate table with active orders"}
	}
	if c.HasHeldOrder {
		// FloCafe main/routes/tables.ts:617-624
		return machine.Reason{Code: "table_has_held_order", Message: "Cannot deactivate table with held orders"}
	}
	return nil
}

var tableStates = []string{"available", "occupied", "reserved", "cleaning", "held"}

var tableStatuses = []string{"available", "occupied", "reserved", "cleaning", "held"}

// Table is the tables.status machine. Every tables.status write goes through
// this machine: release (main/db.ts:12647-12668), occupy on a new dine-in
// order (main/routes/orders.ts:2864) and move-order target
// (main/routes/tables.ts:774), hold/clear_hold (main/routes/held-orders.ts:357,419),
// archive (main/routes/tables.ts:628), and manual status
// (main/routes/tables.ts:841,907-916).
var Table = machine.Def[TableCtx]{
	ID:      "table",
	Initial: "available",
	States:  tableStates,
	T: []machine.T[TableCtx]{
		// releaseTableIfUnoccupied: main/db.ts:12647-12668 writes available or held
		// from any current status.
		{Event: "release", From: tableStates, To: "held", Guard: guardTableHeldOrder},
		{Event: "release", From: tableStates, To: "available", Guard: guardTableNoHeldOrder},
		// Dine-in create and move table write occupied: main/routes/orders.ts:2864, tables.ts:774.
		{Event: "occupy", From: tableStates, To: "occupied"},
		// Save held order writes held: main/routes/held-orders.ts:357.
		{Event: "hold", From: tableStates, To: "held", Guard: guardTableHold},
		// Delete held order or discard held cart writes available from held:
		// main/routes/held-orders.ts:419, main/services/removal/held-carts.ts:52.
		{Event: "clear_hold", From: []string{"held"}, To: "available"},
		// Clear reservation writes available from reserved:
		// main/services/removal/store.ts:81, main/services/removal/people.ts:122.
		{Event: "clear_reservation", From: []string{"reserved"}, To: "available"},
		// Archive deactivates and writes available: main/routes/tables.ts:628.
		{Event: "archive", From: tableStates, To: "available", Guard: guardTableArchive},
		// PATCH /api/tables/:id/status accepts any of the 5 statuses:
		// main/routes/tables.ts:841,907-916.
		{Event: "set_available", From: tableStates, To: "available", Guard: guardTableManualStatus("available")},
		{Event: "set_occupied", From: tableStates, To: "occupied", Guard: guardTableManualStatus("occupied")},
		{Event: "set_reserved", From: tableStates, To: "reserved", Guard: guardTableManualStatus("reserved")},
		{Event: "set_cleaning", From: tableStates, To: "cleaning", Guard: guardTableManualStatus("cleaning")},
		{Event: "set_held", From: tableStates, To: "held", Guard: guardTableManualStatus("held")},
	},
}

// loadTableCtx reads the facts the Table guards need. A missing table returns
// sql.ErrNoRows.
func loadTableCtx(ctx context.Context, x Execer, tableID string) (string, TableCtx, error) {
	var status string
	var active int
	err := x.QueryRowContext(ctx,
		`SELECT COALESCE(status, 'available'), COALESCE(is_active, 1) FROM tables WHERE id = ?`,
		tableID).Scan(&status, &active)
	if err != nil {
		return "", TableCtx{}, err
	}
	c := TableCtx{Inactive: active == 0}
	var one int
	err = x.QueryRowContext(ctx,
		`SELECT 1 FROM orders WHERE table_id = ? AND status NOT IN ('completed', 'cancelled') LIMIT 1`,
		tableID).Scan(&one)
	if err == nil {
		c.HasActiveOrder = true
	} else if err != sql.ErrNoRows {
		return "", TableCtx{}, err
	}
	err = x.QueryRowContext(ctx, `SELECT 1 FROM held_orders WHERE table_id = ? LIMIT 1`, tableID).Scan(&one)
	if err == nil {
		c.HasHeldOrder = true
	} else if err != sql.ErrNoRows {
		return "", TableCtx{}, err
	}
	return status, c, nil
}

func touchTable(ctx context.Context, x Execer, tableID, timestamp string) error {
	if strings.TrimSpace(timestamp) == "" {
		timestamp = store.NowDB()
	}
	_, err := x.ExecContext(ctx, `UPDATE tables SET updated_at = ? WHERE id = ?`, timestamp, tableID)
	return err
}

// TableOccupy ports the dine-in create / move-order target write
// (main/routes/orders.ts:2864, main/routes/tables.ts:774). A missing table is
// ignored, like FloCafe's UPDATE that changes no row.
func TableOccupy(ctx context.Context, x Execer, tableID, timestamp string) (string, error) {
	if strings.TrimSpace(tableID) == "" {
		return "", nil
	}
	if _, _, err := loadTableCtx(ctx, x, tableID); err == sql.ErrNoRows {
		return "", nil
	} else if err != nil {
		return "", err
	}
	next, _, err := Move(ctx, x, TableFlow, tableID, TableCtx{}, machine.Event{Name: "occupy"})
	if err != nil {
		return "", ExplainRefusal(err)
	}
	if err := touchTable(ctx, x, tableID, timestamp); err != nil {
		return "", err
	}
	return next, nil
}

// TableHold writes held after a held order is saved (main/routes/held-orders.ts:357).
func TableHold(ctx context.Context, x Execer, tableID, timestamp string) (string, error) {
	_, c, err := loadTableCtx(ctx, x, tableID)
	if err != nil {
		return "", err
	}
	next, _, err := Move(ctx, x, TableFlow, tableID, c, machine.Event{Name: "hold"})
	if err != nil {
		return "", ExplainRefusal(err)
	}
	if err := touchTable(ctx, x, tableID, timestamp); err != nil {
		return "", err
	}
	return next, nil
}

// TableClearHold writes available after a held order is deleted
// (main/routes/held-orders.ts:419). FloCafe's UPDATE only matches status held,
// so another status is left alone.
func TableClearHold(ctx context.Context, x Execer, tableID, timestamp string) (string, error) {
	status, c, err := loadTableCtx(ctx, x, tableID)
	if err != nil {
		return "", err
	}
	if status != "held" {
		return status, nil
	}
	next, _, err := Move(ctx, x, TableFlow, tableID, c, machine.Event{Name: "clear_hold"})
	if err != nil {
		return "", ExplainRefusal(err)
	}
	if err := touchTable(ctx, x, tableID, timestamp); err != nil {
		return "", err
	}
	return next, nil
}

// TableArchive writes available when a table is deactivated
// (main/routes/tables.ts:628).
func TableArchive(ctx context.Context, x Execer, tableID, timestamp string) (string, error) {
	_, c, err := loadTableCtx(ctx, x, tableID)
	if err != nil {
		return "", err
	}
	next, _, err := Move(ctx, x, TableFlow, tableID, c, machine.Event{Name: "archive"})
	if err != nil {
		return "", ExplainRefusal(err)
	}
	if err := touchTable(ctx, x, tableID, timestamp); err != nil {
		return "", err
	}
	return next, nil
}

// TableSetStatus ports PATCH /api/tables/:id/status
// (main/routes/tables.ts:841,907-916).
func TableSetStatus(ctx context.Context, x Execer, tableID, status, timestamp string) (string, error) {
	valid := false
	for _, s := range tableStatuses {
		if s == status {
			valid = true
			break
		}
	}
	if !valid {
		return "", &machine.RefusalError{Reasons: []machine.Reason{{
			Code:    "invalid_status",
			Message: "Invalid status. Use: available, occupied, reserved, cleaning, held",
		}}}
	}
	_, c, err := loadTableCtx(ctx, x, tableID)
	if err != nil {
		return "", err
	}
	next, _, err := Move(ctx, x, TableFlow, tableID, c, machine.Event{Name: "set_" + status})
	if err != nil {
		return "", ExplainRefusal(err)
	}
	if err := touchTable(ctx, x, tableID, timestamp); err != nil {
		return "", err
	}
	return next, nil
}

// ReleaseTableIfUnoccupied ports FloCafe main/db.ts:12647-12668: when the
// table has no active order, it turns held if a held order exists, else
// available. It returns the new status, or "" when the table was left alone.
func ReleaseTableIfUnoccupied(ctx context.Context, x Execer, tableID, timestamp string) (string, error) {
	if strings.TrimSpace(tableID) == "" {
		return "", nil
	}
	var one int
	err := x.QueryRowContext(ctx,
		`SELECT 1 FROM orders WHERE table_id = ? AND status NOT IN ('completed', 'cancelled') LIMIT 1`,
		tableID).Scan(&one)
	if err == nil {
		return "", nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	hasHeld := false
	err = x.QueryRowContext(ctx, `SELECT 1 FROM held_orders WHERE table_id = ? LIMIT 1`, tableID).Scan(&one)
	if err == nil {
		hasHeld = true
	} else if err != sql.ErrNoRows {
		return "", err
	}
	next, _, err := Move(ctx, x, TableFlow, tableID, TableCtx{HasHeldOrder: hasHeld},
		machine.Event{Name: "release"})
	if err != nil {
		return "", ExplainRefusal(err)
	}
	if err := touchTable(ctx, x, tableID, timestamp); err != nil {
		return "", err
	}
	return next, nil
}
