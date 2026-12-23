package pos

import (
	"database/sql"
	"errors"

	"github.com/shopspring/decimal"
)

// FloCafe applies and removes coupons (main/routes/coupons.ts). This app only
// keeps an order that already has one right when it edits it.

// errCouponOnOrder is FloCafe's coupon_on_order refusal (main/services/coupons.ts
// clearCouponForManualDiscount).
var errCouponOnOrder = errors.New("This order has a coupon. Confirm before replacing it with a manual discount.")

func orderCouponCode(tx *sql.Tx, orderID int64) (string, error) {
	var code string
	err := tx.QueryRow(`SELECT COALESCE(coupon_code,'') FROM orders WHERE id = ?`, orderID).Scan(&code)
	return code, err
}

// keepOrderCoupon is what the coupon takes off the edited order under the terms
// it was given. kept is false when the order is now below the minimum and the
// coupon came off (main/services/coupons.ts keepOrderCoupon). This app never
// changes an order's customer, so that branch is not ported.
func keepOrderCoupon(tx *sql.Tx, orderID int64, active []orderActionItem, decimals int, actorID, now string) (amount float64, kept bool, err error) {
	var dtype string
	var value, minSubtotal float64
	var maxDiscount sql.NullFloat64
	err = tx.QueryRow(`SELECT discount_type, value, max_discount, min_subtotal FROM coupon_redemptions
		WHERE order_id = ? AND released_at IS NULL`, orderID).Scan(&dtype, &value, &maxDiscount, &minSubtotal)
	if err == sql.ErrNoRows {
		return 0, true, nil
	}
	if err != nil {
		return 0, false, err
	}
	eligible := decimal.Zero
	for _, it := range active {
		// A line with its own discount earns nothing more from a coupon.
		if it.DiscountAmount <= 0 {
			eligible = eligible.Add(decimal.NewFromFloat(it.Subtotal))
		}
	}
	if !eligible.IsPositive() || eligible.LessThan(decimal.NewFromFloat(minSubtotal)) {
		return 0, false, releaseCoupon(tx, orderID, "below_minimum", actorID, now)
	}
	off := decimal.NewFromFloat(value)
	if dtype == "percentage" {
		off = off.Mul(eligible).Div(decimal.NewFromInt(100))
		if maxDiscount.Valid {
			off = decimal.Min(off, decimal.NewFromFloat(maxDiscount.Float64))
		}
	}
	return decimal.Min(off, eligible).Round(int32(decimals)).InexactFloat64(), true, nil
}

// releaseCoupon takes the coupon off the order and hands the use back
// (main/services/coupons.ts releaseCoupon). The caller rewrites the totals.
func releaseCoupon(tx *sql.Tx, orderID int64, reason, actorID, now string) error {
	var id, code, appliedBy string
	found := tx.QueryRow(`SELECT id, code, applied_by FROM coupon_redemptions
		WHERE order_id = ? AND released_at IS NULL`, orderID).Scan(&id, &code, &appliedBy)
	if found != nil && found != sql.ErrNoRows {
		return found
	}
	if found == nil {
		if _, err := tx.Exec(`UPDATE coupon_redemptions SET released_at = ?, release_reason = ? WHERE id = ?`,
			now, reason, id); err != nil {
			return err
		}
	}
	const clear = `coupon_code = NULL, discount_type = NULL, discount_value = NULL, discount_reason = NULL`
	if _, err := tx.Exec(`UPDATE orders SET `+clear+` WHERE id = ?`, orderID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE bills SET `+clear+` WHERE order_id = ?
		AND payment_status IN ('unpaid', 'partial', 'partially_paid')`, orderID); err != nil {
		return err
	}
	if found != nil {
		return nil
	}
	if actorID == "" {
		actorID = appliedBy
	}
	return writeOrderAudit(tx, orderID, nil, actorID, "coupon_removed", map[string]any{"code": code, "reason": reason})
}
