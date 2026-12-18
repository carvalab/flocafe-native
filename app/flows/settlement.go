package flows

import (
	"context"
	"database/sql"
	"strings"

	"app/machine"
	"app/store"
)

// ReconcileOrderSettlement ports FloCafe's reconcileOrderSettlement
// (main/routes/bills.ts:3146-3210), called after a bill is paid at bills.ts:3262,
// :3448 and :3614. In the caller's transaction: when every bill of the order
// is settled, an awaiting_payment checkout stage turns paid, a released open
// order becomes completed through the Order machine, and its table is
// released (main/db.ts:12647-12668). A DB without the newer orders columns
// treats every order as released and has no checkout_stage.
// Not ported: the dispatch_policy = 'on_payment' branch, because the MVP has
// no post-payment release step (bills.ts:3107-3144).
func ReconcileOrderSettlement(ctx context.Context, x Execer, orderID int64, changedAt string) error {
	hasRelease := execerHasColumn(ctx, x, "orders", "release_status")
	hasDispatch := execerHasColumn(ctx, x, "orders", "dispatch_policy")
	hasStage := execerHasColumn(ctx, x, "orders", "checkout_stage")
	hasCompletedAt := execerHasColumn(ctx, x, "orders", "completed_at")
	hasUpdatedAt := execerHasColumn(ctx, x, "orders", "updated_at")

	sel := `SELECT COALESCE(status,''), COALESCE(table_id,'')`
	var status, tableID, release, dispatch, stage string
	dest := []any{&status, &tableID}
	if hasRelease {
		sel += `, COALESCE(release_status,'')`
		dest = append(dest, &release)
	}
	if hasDispatch {
		sel += `, COALESCE(dispatch_policy,'')`
		dest = append(dest, &dispatch)
	}
	if hasStage {
		sel += `, COALESCE(checkout_stage,'')`
		dest = append(dest, &stage)
	}
	err := x.QueryRowContext(ctx, sel+` FROM orders WHERE id = ?`, orderID).Scan(dest...)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if dispatch == "on_payment" {
		return nil
	}
	var one int
	err = x.QueryRowContext(ctx, `SELECT 1 FROM bills WHERE order_id = ?
		AND payment_status NOT IN ('paid', 'refunded', 'partially_refunded') LIMIT 1`, orderID).Scan(&one)
	if err == nil {
		return nil // an unpaid sibling bill keeps the order open
	}
	if err != sql.ErrNoRows {
		return err
	}
	if strings.TrimSpace(changedAt) == "" {
		changedAt = store.NowDB()
	}
	if hasStage && stage == "awaiting_payment" {
		if _, err := x.ExecContext(ctx,
			`UPDATE orders SET checkout_stage = 'paid', updated_at = ? WHERE id = ?`,
			changedAt, orderID); err != nil {
			return err
		}
	}
	// FloCafe main/services/scheduled-orders.ts:133 treats only a non-empty
	// release_status other than 'released' as unreleased.
	unreleased := hasRelease && release != "" && release != "released"
	switch status {
	case "pending", "preparing", "ready", "served":
	default:
		return nil // cancelled, completed or legacy state stays as is
	}
	if unreleased {
		return nil
	}
	if _, _, err := Move(ctx, x, OrderFlow, orderID, OrderCtx{PaymentSettled: true},
		machine.Event{Name: "settle_complete"}); err != nil {
		return ExplainRefusal(err)
	}
	var sets []string
	var args []any
	if hasCompletedAt {
		sets = append(sets, "completed_at = COALESCE(completed_at, ?)")
		args = append(args, changedAt)
	}
	if hasUpdatedAt {
		sets = append(sets, "updated_at = ?")
		args = append(args, changedAt)
	}
	if len(sets) > 0 {
		args = append(args, orderID)
		if _, err := x.ExecContext(ctx, `UPDATE orders SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...); err != nil {
			return err
		}
	}
	if strings.TrimSpace(tableID) != "" {
		if _, err := ReleaseTableIfUnoccupied(ctx, x, tableID, changedAt); err != nil {
			return err
		}
	}
	return nil
}

// execerHasColumn reads PRAGMA table_info through QueryRowContext so it works
// for both *sql.DB and *sql.Tx without extending Execer.
func execerHasColumn(ctx context.Context, x Execer, table, column string) bool {
	var n int
	err := x.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('`+table+`') WHERE name = ?`, column).Scan(&n)
	return err == nil && n > 0
}
