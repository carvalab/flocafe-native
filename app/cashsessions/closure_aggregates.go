package cashsessions

import (
	"database/sql"
	"encoding/json"
	"math"
	"strings"

	"github.com/shopspring/decimal"
)

type staffSaleRow struct {
	UserID       string `json:"user_id"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	RevenueCents int64  `json:"revenue_cents"`
	OrderCount   int64  `json:"orderCount"`
	revenue      float64
}

type partnerSaleRow struct {
	Channel             string  `json:"channel"`
	Provider            *string `json:"provider"`
	Orders              int64   `json:"orders"`
	SalesMinor          int64   `json:"sales_minor"`
	CommissionMinor     int64   `json:"commission_minor"`
	DeliveryCostMinor   int64   `json:"delivery_cost_minor"`
	RiderCashMinor      int64   `json:"rider_cash_returned_minor"`
	NetMinor            int64   `json:"net_minor"`
	PayoutExpectedMinor int64   `json:"payout_expected_minor"`
}

type salesByTypeRow struct {
	Type       string `json:"type"`
	Count      int64  `json:"count"`
	TotalCents int64  `json:"total_cents"`
}

type closureExtras struct {
	DiscountCents     int64            `json:"discountCents"`
	VoidCount         int64            `json:"voidCount"`
	VoidedCents       int64            `json:"voidedCents"`
	CancellationCount int64            `json:"cancellationCount"`
	CancelledCents    int64            `json:"cancelledCents"`
	SalesByOrderType  []salesByTypeRow `json:"salesByOrderType"`
	PartnerSales      []partnerSaleRow `json:"partnerSales,omitempty"`
}

// sessionStaffSales ports the session branch of the staff sales query in
// main/routes/cash-closures.ts:837.
func sessionStaffSales(tx *sql.Tx, session Session, end string, factor int64) ([]staffSaleRow, error) {
	q := `WITH payment_lines AS (
			SELECT b.id AS bill_id,
				CAST(json_extract(je.value, '$.amount') AS REAL) AS amount,
				CAST(json_extract(je.value, '$.cash_session_id') AS INTEGER) AS line_session,
				` + legacyPaymentLineTimeSQL + ` AS line_time
			FROM bills b
			JOIN json_each(CASE
				WHEN json_valid(b.payment_details) AND json_type(b.payment_details) = 'array' THEN b.payment_details
				WHEN json_valid(b.payment_details) THEN json_array(b.payment_details)
				ELSE '[]' END) je
			WHERE b.paid_at IS NOT NULL AND json_type(je.value) = 'object'
		),
		owned_bill_totals AS (
			SELECT bill_id, SUM(amount) AS session_paid_amount
			FROM payment_lines
			WHERE line_session = ? OR (line_session IS NULL AND line_time >= datetime(?) AND line_time < datetime(?))
			GROUP BY bill_id
		)
		SELECT u.id AS user_id, u.name AS name, u.role AS role,
			COALESCE(SUM(obt.session_paid_amount), 0) AS revenue,
			COUNT(b.id) AS orderCount
		FROM owned_bill_totals obt
		JOIN bills b ON b.id = obt.bill_id
		JOIN orders o ON o.id = b.order_id
		JOIN users u ON u.id = o.user_id
		GROUP BY u.id
		ORDER BY revenue DESC
		LIMIT 20`
	rows, err := tx.Query(q, session.ID, session.OpenedAt, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []staffSaleRow{}
	for rows.Next() {
		var r staffSaleRow
		var userId, name, role sql.NullString
		var revenue sql.NullFloat64
		var count sql.NullInt64
		if err := rows.Scan(&userId, &name, &role, &revenue, &count); err != nil {
			return nil, err
		}
		r.UserID = userId.String
		r.Name = name.String
		r.Role = role.String
		r.revenue = revenue.Float64
		r.RevenueCents = int64(math.Round(revenue.Float64 * float64(factor)))
		r.OrderCount = count.Int64
		out = append(out, r)
	}
	return out, rows.Err()
}

// sessionCashMovements ports listCashDrawerMovementsForSession
// (main/routes/cash-closures.ts:252, includeVoided=false).
func sessionCashMovements(tx *sql.Tx, session Session, end string) ([]Movement, error) {
	rows, err := tx.Query(`SELECT m.id, m.business_date, m.movement_type, m.amount_cents, m.reason,
		m.created_by, m.created_at, m.voided_at, m.voided_by, m.void_reason, m.cash_session_id,
		cu.name, vu.name, s.opening_float_cents
		FROM cash_drawer_movements m
		LEFT JOIN cash_sessions s ON s.id = m.cash_session_id
		LEFT JOIN users cu ON cu.id = m.created_by
		LEFT JOIN users vu ON vu.id = m.voided_by
		WHERE (m.cash_session_id = ? OR (m.cash_session_id IS NULL AND m.created_at >= ? AND m.created_at < ?))
			AND m.voided_at IS NULL
		ORDER BY m.created_at DESC, m.id DESC`, session.ID, session.OpenedAt, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Movement{}
	for rows.Next() {
		var m Movement
		var reason, voidedAt, voidedBy, voidReason, createdByName, voidedByName sql.NullString
		var sessionID sql.NullInt64
		var sessionFloat sql.NullInt64
		if err := rows.Scan(&m.ID, &m.BusinessDate, &m.MovementType, &m.AmountCents, &reason,
			&m.CreatedBy, &m.CreatedAt, &voidedAt, &voidedBy, &voidReason, &sessionID,
			&createdByName, &voidedByName, &sessionFloat); err != nil {
			return nil, err
		}
		if reason.Valid {
			m.Reason = &reason.String
		}
		if voidedAt.Valid {
			m.VoidedAt = &voidedAt.String
		}
		if voidedBy.Valid {
			m.VoidedBy = &voidedBy.String
		}
		if voidReason.Valid {
			m.VoidReason = &voidReason.String
		}
		if sessionID.Valid {
			m.CashSessionID = &sessionID.Int64
		}
		if createdByName.Valid {
			m.CreatedByName = &createdByName.String
		}
		if voidedByName.Valid {
			m.VoidedByName = &voidedByName.String
		}
		if m.MovementType == "opening_float" && sessionID.Valid && sessionID.Int64 == session.ID && sessionFloat.Int64 > 0 {
			m.AmountCents = sessionFloat.Int64
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type sessionTaxBill struct {
	id       int64
	orderID  int64
	splitGID string
	total    sql.NullFloat64
	paidAt   sql.NullString
	taxAmt   sql.NullFloat64
	snapshot sql.NullString
	breakdn  sql.NullString
	created  sql.NullString
}

type paymentLineInfo struct {
	amountMinor int64
	owned       bool
}

// sessionTaxComponents ports the session tax branch of computePeriodAggregates
// (main/routes/cash-closures.ts:905-1165).
func sessionTaxComponents(tx *sql.Tx, session Session, end string, factor int64) ([]TaxComponent, error) {
	const noSessionID = 0
	billsQuery := `SELECT b.id, COALESCE(b.order_id,0), COALESCE(b.split_group_id,''), b.total, b.paid_at,
		b.tax_amount, b.tax_snapshot, b.tax_breakdown, b.created_at
		FROM bills b
		LEFT JOIN orders o ON o.id = b.order_id
		WHERE b.payment_details IS NOT NULL
			AND (
				NULLIF(TRIM(b.paid_at), '') IS NOT NULL
				OR (o.id IS NOT NULL AND COALESCE(o.status, '') != 'cancelled')
			)
			AND EXISTS (
				SELECT 1 FROM json_each(CASE
					WHEN json_valid(b.payment_details) AND json_type(b.payment_details) = 'array' THEN b.payment_details
					WHEN json_valid(b.payment_details) THEN json_array(b.payment_details)
					ELSE '[]' END) je
				WHERE json_type(je.value) = 'object'
					AND (
						(
							NULLIF(json_extract(je.value, '$.cash_session_id'), '') IS NOT NULL
							AND CAST(json_extract(je.value, '$.cash_session_id') AS INTEGER) = ?
						)
						OR (
							NULLIF(json_extract(je.value, '$.cash_session_id'), '') IS NULL
							AND ` + legacyPaymentLineTimeSQL + ` >= datetime(?)
							AND ` + legacyPaymentLineTimeSQL + ` < datetime(?)
							AND COALESCE(
								(
									SELECT cs.id FROM cash_sessions cs
									WHERE ` + legacyPaymentLineTimeSQL + ` >= datetime(cs.opened_at)
										AND (cs.closed_at IS NULL OR ` + legacyPaymentLineTimeSQL + ` < datetime(cs.closed_at))
									ORDER BY datetime(cs.opened_at) DESC, cs.id DESC
									LIMIT 1
								),
								?
							) = ?
						)
					)
			)
		ORDER BY COALESCE(b.paid_at, b.created_at), b.id`
	rows, err := tx.Query(billsQuery, session.ID, session.OpenedAt, end, noSessionID, session.ID)
	if err != nil {
		return nil, err
	}
	var bills []sessionTaxBill
	for rows.Next() {
		var b sessionTaxBill
		if err := rows.Scan(&b.id, &b.orderID, &b.splitGID, &b.total, &b.paidAt, &b.taxAmt,
			&b.snapshot, &b.breakdn, &b.created); err != nil {
			rows.Close()
			return nil, err
		}
		bills = append(bills, b)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	perBill := make([][]TaxComponent, len(bills))
	for i, bill := range bills {
		doc, err := loadTaxDocument(tx, bill)
		if err != nil {
			return nil, err
		}
		lines, err := billPaymentLines(tx, bill.id, session, end, factor, noSessionID)
		if err != nil {
			return nil, err
		}
		var owned []paymentLineInfo
		var sumAll, ownedSum int64
		for _, l := range lines {
			sumAll += l.amountMinor
			if l.owned {
				owned = append(owned, l)
				ownedSum += l.amountMinor
			}
		}
		if len(owned) == 0 {
			perBill[i] = nil
			continue
		}
		var billTotalFromCol int64
		if bill.total.Valid && bill.total.Float64 > 0 {
			billTotalFromCol = int64(math.Round(bill.total.Float64 * float64(factor)))
		}
		isSettled := bill.paidAt.Valid && strings.TrimSpace(bill.paidAt.String) != ""
		billTotalMinor := billTotalFromCol
		if isSettled {
			billTotalMinor = sumAll
		} else if sumAll > billTotalMinor {
			billTotalMinor = sumAll
		}
		if len(lines) > 0 && len(owned) == len(lines) && (isSettled || (billTotalMinor > 0 && ownedSum >= billTotalMinor)) {
			perBill[i] = resolveTaxComponents(doc)
			continue
		}
		docComponents := resolveTaxComponents(doc)
		if len(docComponents) == 0 {
			perBill[i] = nil
			continue
		}
		compMinors, totalMinor := roundComponentsToMinorUnits(docComponents, factor)
		remainingPool := billTotalMinor
		remainingComp := append([]int64(nil), compMinors...)
		remainingTotal := totalMinor
		sessionComp := make([]int64, len(docComponents))
		for _, line := range lines {
			lineMinor := line.amountMinor
			var shares []int64
			switch {
			case lineMinor <= 0 && remainingPool > 0:
				shares = make([]int64, len(docComponents))
			case remainingPool-lineMinor <= 0:
				shares = append([]int64(nil), remainingComp...)
				remainingComp = make([]int64, len(docComponents))
				remainingTotal = 0
				remainingPool = 0
			default:
				pairWeights := []float64{float64(lineMinor), float64(remainingPool - lineMinor)}
				entries := make([][]int64, len(remainingComp))
				for ci, minor := range remainingComp {
					entries[ci] = allocateSignedMinorUnits(minor, pairWeights)
				}
				if len(entries) > 1 {
					targetPair := allocateSignedMinorUnits(remainingTotal, pairWeights)
					reconcileSnapshotAllocations(entries, targetPair)
				}
				shares = make([]int64, len(entries))
				newRemaining := make([]int64, len(entries))
				for ci, alloc := range entries {
					shares[ci] = alloc[0]
					newRemaining[ci] = alloc[1]
				}
				remainingComp = newRemaining
				remainingTotal = 0
				for _, m := range remainingComp {
					remainingTotal += m
				}
				remainingPool -= lineMinor
			}
			if line.owned {
				for ci := range shares {
					sessionComp[ci] += shares[ci]
				}
			}
		}
		var allocated []TaxComponent
		for ci := range docComponents {
			minorShare := sessionComp[ci]
			if minorShare == 0 && compMinors[ci] != 0 {
				continue
			}
			amt := decimal.NewFromInt(minorShare).Div(decimal.NewFromInt(factor)).Round(6)
			f, _ := amt.Float64()
			allocated = append(allocated, TaxComponent{Title: docComponents[ci].Title, Rate: docComponents[ci].Rate, Amount: f})
		}
		perBill[i] = allocated
	}
	return mergeDisplayTaxComponents(perBill), nil
}

func loadTaxDocument(tx *sql.Tx, bill sessionTaxBill) (taxDocument, error) {
	doc := taxDocument{taxSource: taxSource{TaxSnapshot: bill.snapshot.String, TaxBreakdown: bill.breakdn.String}}
	if bill.taxAmt.Valid {
		doc.TaxAmount = bill.taxAmt.Float64
	}
	// A split child bill carries its own allocated per-item breakdown; read the
	// items from that array so the source order's full items are not counted.
	if bill.splitGID != "" {
		if items, ok := syntheticItemsFromNestedBreakdown(bill.breakdn.String); ok {
			doc.Items = items
			return doc, nil
		}
	}
	rows, err := tx.Query(`SELECT COALESCE(status,''), COALESCE(tax_snapshot,''), COALESCE(tax_breakdown,'')
		FROM order_items WHERE order_id = ? ORDER BY id`, bill.orderID)
	if err != nil {
		return doc, err
	}
	defer rows.Close()
	for rows.Next() {
		var status, snapshot, breakdown string
		if err := rows.Scan(&status, &snapshot, &breakdown); err != nil {
			return doc, err
		}
		doc.Items = append(doc.Items, taxSource{TaxSnapshot: snapshot, TaxBreakdown: breakdown, Status: status})
	}
	return doc, rows.Err()
}

func syntheticItemsFromNestedBreakdown(raw string) ([]taxSource, bool) {
	var root any
	dec := json.NewDecoder(strings.NewReader(strings.TrimSpace(raw)))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		return nil, false
	}
	arr, ok := root.([]any)
	if !ok || len(arr) == 0 {
		return nil, false
	}
	if _, nested := arr[0].([]any); !nested {
		return nil, false
	}
	items := make([]taxSource, 0, len(arr))
	for _, entry := range arr {
		items = append(items, taxSource{TaxBreakdown: entry, Status: "pending"})
	}
	return items, true
}

func billPaymentLines(tx *sql.Tx, billID int64, session Session, end string, factor int64, noSessionID int64) ([]paymentLineInfo, error) {
	q := `WITH lines AS (
			SELECT CAST(je.key AS INTEGER) AS line_index,
				json_extract(je.value, '$.amount') AS raw_amount,
				NULLIF(json_extract(je.value, '$.cash_session_id'), '') AS raw_session_id,
				` + legacyPaymentLineTimeSQL + ` AS line_time
			FROM bills b
			JOIN json_each(CASE
				WHEN json_valid(b.payment_details) AND json_type(b.payment_details) = 'array' THEN b.payment_details
				WHEN json_valid(b.payment_details) THEN json_array(b.payment_details)
				ELSE '[]' END) je
			WHERE b.id = ? AND json_type(je.value) = 'object'
		)
		SELECT raw_amount,
			CASE
				WHEN raw_session_id IS NOT NULL THEN
					CASE WHEN CAST(raw_session_id AS INTEGER) = ? THEN 1 ELSE 0 END
				WHEN line_time >= datetime(?) AND line_time < datetime(?) THEN
					CASE
						WHEN COALESCE(
							(
								SELECT cs.id FROM cash_sessions cs
								WHERE line_time >= datetime(cs.opened_at)
									AND (cs.closed_at IS NULL OR line_time < datetime(cs.closed_at))
								ORDER BY datetime(cs.opened_at) DESC, cs.id DESC
								LIMIT 1
							),
							?
						) = ? THEN 1
						ELSE 0
					END
				ELSE 0
			END AS owned_within_end
		FROM lines ORDER BY line_index ASC`
	rows, err := tx.Query(q, billID, session.ID, session.OpenedAt, end, noSessionID, session.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []paymentLineInfo
	factorDec := decimal.NewFromInt(factor)
	for rows.Next() {
		var raw any
		var owned int64
		if err := rows.Scan(&raw, &owned); err != nil {
			return nil, err
		}
		var amountMinor int64
		if d, ok := decimalOrNil(raw); ok && d.IsPositive() {
			amountMinor = d.Mul(factorDec).Round(0).IntPart()
		}
		out = append(out, paymentLineInfo{amountMinor: amountMinor, owned: owned == 1})
	}
	return out, rows.Err()
}

func computeClosureExtras(tx *sql.Tx, start, end string, factor int64) (closureExtras, error) {
	extras := closureExtras{SalesByOrderType: []salesByTypeRow{}}
	cents := func(v float64) int64 { return int64(math.Round(v * float64(factor))) }
	paidOrders := `SELECT b.order_id FROM bills b WHERE b.paid_at >= ? AND b.paid_at < ?`
	var orderDiscount, itemDiscount float64
	if err := tx.QueryRow(`SELECT COALESCE(SUM(o.discount_amount), 0) FROM orders o WHERE o.id IN (`+paidOrders+`)`, start, end).
		Scan(&orderDiscount); err != nil {
		return extras, err
	}
	if err := tx.QueryRow(`SELECT COALESCE(SUM(oi.discount_amount), 0) FROM order_items oi
		WHERE oi.order_id IN (`+paidOrders+`)
			AND oi.status NOT IN ('cancelled', 'voided', 'void_adjustment', 'refunded')
			AND oi.discount_amount > 0`, start, end).Scan(&itemDiscount); err != nil {
		return extras, err
	}
	extras.DiscountCents = cents(orderDiscount + itemDiscount)
	var voidedTotal float64
	if err := tx.QueryRow(`SELECT COUNT(*), COALESCE(SUM(total), 0) FROM order_items
		WHERE status = 'voided' AND voided_at >= ? AND voided_at < ?`, start, end).
		Scan(&extras.VoidCount, &voidedTotal); err != nil {
		return extras, err
	}
	extras.VoidedCents = cents(voidedTotal)
	var cancelledTotal float64
	if err := tx.QueryRow(`SELECT COUNT(*), COALESCE(SUM(total), 0) FROM orders
		WHERE status = 'cancelled' AND cancelled_at >= ? AND cancelled_at < ?`, start, end).
		Scan(&extras.CancellationCount, &cancelledTotal); err != nil {
		return extras, err
	}
	extras.CancelledCents = cents(cancelledTotal)
	rows, err := tx.Query(`SELECT COALESCE(NULLIF(o.type, ''), 'takeaway') AS type, COUNT(*), COALESCE(SUM(b.paid_amount), 0)
		FROM bills b JOIN orders o ON o.id = b.order_id
		WHERE b.paid_at >= ? AND b.paid_at < ?
		GROUP BY 1 ORDER BY 3 DESC, type ASC`, start, end)
	if err != nil {
		return extras, err
	}
	for rows.Next() {
		var row salesByTypeRow
		var total float64
		if err := rows.Scan(&row.Type, &row.Count, &total); err != nil {
			rows.Close()
			return extras, err
		}
		row.TotalCents = cents(total)
		extras.SalesByOrderType = append(extras.SalesByOrderType, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return extras, err
	}
	rows.Close()
	var table string
	if tx.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'channel_orders'`).Scan(&table) == nil {
		extras.PartnerSales = []partnerSaleRow{}
	}
	return extras, nil
}

func currencyMinorFactor(m map[string]string) int64 {
	return int64(math.Round(currencyFactor(m)))
}

// sessionClosureColumns builds the four JSON columns of a session close row.
func sessionClosureColumns(tx *sql.Tx, session Session, closedAt string, factor int64) (
	staffSalesJSON, taxComponentsJSON, cashMovementsJSON, extrasJSON string, err error) {
	marshal := func(v any) (string, error) {
		b, err := json.Marshal(v)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	staff, err := sessionStaffSales(tx, session, closedAt, factor)
	if err != nil {
		return "", "", "", "", err
	}
	if staffSalesJSON, err = marshal(staff); err != nil {
		return "", "", "", "", err
	}
	taxComponents, err := sessionTaxComponents(tx, session, closedAt, factor)
	if err != nil {
		return "", "", "", "", err
	}
	if taxComponentsJSON, err = marshal(taxComponents); err != nil {
		return "", "", "", "", err
	}
	movements, err := sessionCashMovements(tx, session, closedAt)
	if err != nil {
		return "", "", "", "", err
	}
	if cashMovementsJSON, err = marshal(movements); err != nil {
		return "", "", "", "", err
	}
	extras, err := computeClosureExtras(tx, session.OpenedAt, closedAt, factor)
	if err != nil {
		return "", "", "", "", err
	}
	if extrasJSON, err = marshal(extras); err != nil {
		return "", "", "", "", err
	}
	return staffSalesJSON, taxComponentsJSON, cashMovementsJSON, extrasJSON, nil
}
